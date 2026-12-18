package documents

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/ui"
)

// maxUntitledIndex 是自动起名时最多尝试的序号，防止死循环。
const maxUntitledIndex = 1000

// sameVaults 比较两个仓库列表内容是否相同，供切片信号决定要不要通知界面。
func sameVaults(left, right []Vault) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// sameLinks 比较两个已链接文件列表内容是否相同，供切片信号决定要不要通知界面。
func sameLinks(left, right []LinkedFile) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// pendingSwitch 是一次等待用户决定「先保存还是放弃修改」的文稿切换动作。
type pendingSwitch struct {
	// next 是决定之后要执行的动作：打开、新建或关闭文稿。
	next func()
}

// Service 是文稿模式的服务：持有仓库/链接列表、当前文稿与文件树信号，
// 并负责扫描、读写文件与文件对话框。
//
// 除特别说明外，方法都应在主线程（界面事件或 post 回来的回调）里调用；
// 磁盘读写与对话框放在后台 goroutine，结果通过构造时注入的 post 回到主线程。
type Service struct {
	// repo 是仓库与链接的持久化。
	repo Repository
	// feedback 是全局提示与确认框中心，可为 nil（测试时不弹提示）。
	feedback *feedback.Center
	// post 把后台结果送回主线程；为空时直接执行（测试用）。
	post func(func())

	// defaultDir 是默认文稿目录的绝对路径，始终作为一个仓库显示。
	defaultDir string

	// vaults 是仓库列表信号。
	vaults *ui.Signal[[]Vault]
	// links 是已链接文件列表信号。
	links *ui.Signal[[]LinkedFile]
	// open 是当前文稿信号，零值表示没有打开文稿。
	open *ui.Signal[OpenFile]
	// loading 表示有后台扫描或读文件正在进行。
	loading *ui.Signal[bool]
	// preview 为真时用阅读视图，为假时用源码视图；默认阅读视图。
	preview *ui.Signal[bool]

	// defaultTree 是默认文稿目录的文件树信号。
	defaultTree *ui.Signal[*Node]
	// vaultTrees 按仓库 ID 缓存文件树信号。
	vaultTrees map[string]*ui.Signal[*Node]

	// vaultList 与 linkList 是主线程用的内存快照，内容与信号一致。
	vaultList []Vault
	linkList  []LinkedFile

	// loadingCount 是进行中的后台任务数，归零时 loading 信号复位。
	loadingCount int

	// pending 是正在等待用户决定是否保存的切换动作；nil 表示没有。
	pending *pendingSwitch
}

// New 创建文稿服务：同步读出仓库与链接列表，解析默认文稿目录，但先不扫描
// 文件树（等界面准备好后由 app 调 RefreshTrees）。
//
// 参数 repo 是数据仓库；fb 是全局反馈中心，可为 nil；post 把后台结果送回
// 主线程，可为 nil（测试时直接执行）。
func New(repo Repository, fb *feedback.Center, post func(func())) (*Service, error) {
	if repo == nil {
		return nil, errors.New("文稿服务: 数据仓库不能为空")
	}
	defaultDir, err := platform.DocumentsDir()
	if err != nil {
		return nil, fmt.Errorf("解析默认文稿目录: %w", err)
	}
	defaultDir, err = NormalizePath(defaultDir)
	if err != nil {
		return nil, fmt.Errorf("解析默认文稿目录: %w", err)
	}

	ctx := context.Background()
	vaultList, err := repo.Vaults(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取仓库列表: %w", err)
	}
	linkList, err := repo.Links(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取已链接文件列表: %w", err)
	}
	if vaultList == nil {
		vaultList = []Vault{}
	}
	if linkList == nil {
		linkList = []LinkedFile{}
	}

	service := &Service{
		repo:       repo,
		feedback:   fb,
		post:       post,
		defaultDir: defaultDir,
		vaults:     ui.NewSignalFunc(vaultList, sameVaults),
		links:      ui.NewSignalFunc(linkList, sameLinks),
		open:       ui.NewSignal(OpenFile{}),
		loading:    ui.NewSignal(false),
		// 默认用源码视图：打开文稿就能直接写；阅读视图由右上角切换。
		preview:     ui.NewSignal(false),
		defaultTree: ui.NewSignal[*Node](emptyRoot(defaultDir)),
		vaultTrees:  map[string]*ui.Signal[*Node]{},
		vaultList:   vaultList,
		linkList:    linkList,
	}
	return service, nil
}

// Vaults 返回仓库列表信号（侧边栏的仓库分组跟着它变）。
func (s *Service) Vaults() *ui.Signal[[]Vault] {
	return s.vaults
}

// Links 返回已链接文件列表信号。
func (s *Service) Links() *ui.Signal[[]LinkedFile] {
	return s.links
}

// Open 返回当前文稿信号；没有打开文稿时是零值。
func (s *Service) Open() *ui.Signal[OpenFile] {
	return s.open
}

// Loading 返回后台任务进行中的信号，供界面显示加载状态。
func (s *Service) Loading() *ui.Signal[bool] {
	return s.loading
}

// Preview 返回阅读视图开关信号：true 为阅读视图，false 为源码视图。
func (s *Service) Preview() *ui.Signal[bool] {
	return s.preview
}

// DefaultDir 返回默认文稿目录的绝对路径。
func (s *Service) DefaultDir() string {
	return s.defaultDir
}

// DefaultTree 返回默认文稿目录的文件树；扫描完成前只有根节点。
func (s *Service) DefaultTree() ui.Reader[*Node] {
	return s.defaultTree
}

// VaultTree 返回指定仓库的文件树；仓库还不存在树时返回只有根节点的树，
// 未知 ID 返回空指针信号（不会 panic）。
//
// 参数 vaultID 是仓库主键。
func (s *Service) VaultTree(vaultID string) ui.Reader[*Node] {
	return s.treeSignal(vaultID)
}

// RefreshTrees 在后台重新扫描默认目录与全部仓库的文件树，扫描完成后回到
// 主线程更新信号；打开中的文稿不受影响。
//
// 默认目录不存在时会顺手创建，保证侧边栏里始终能显示这个空仓库。
func (s *Service) RefreshTrees() {
	defaultDir := s.defaultDir
	vaults := append([]Vault{}, s.vaultList...)
	s.beginLoading()
	go func() {
		// 默认文稿目录不存在时建好，空仓库也要在侧边栏里有名字。
		if err := os.MkdirAll(defaultDir, 0o755); err != nil {
			defaultErr := fmt.Errorf("创建默认文稿目录 %s: %w", defaultDir, err)
			s.dispatch(func() {
				s.endLoading()
				s.fail(locales.DocsReadFailed(), defaultErr)
			})
			return
		}
		defaultRoot, defaultErr := Scan(defaultDir, DefaultLimits())
		type vaultScan struct {
			// id 是仓库主键。
			id string
			// root 是扫描出来的树。
			root Node
			// err 是扫描失败的原因。
			err error
		}
		scans := make([]vaultScan, 0, len(vaults))
		for _, vault := range vaults {
			root, err := Scan(vault.Path, DefaultLimits())
			scans = append(scans, vaultScan{id: vault.ID, root: root, err: err})
		}
		s.dispatch(func() {
			s.endLoading()
			if defaultErr != nil {
				s.defaultTree.Set(emptyRoot(defaultDir))
				s.fail(locales.DocsReadFailed(), defaultErr)
			} else {
				root := defaultRoot
				s.defaultTree.Set(&root)
			}
			for _, scan := range scans {
				vault := s.vaultByID(scan.id)
				if vault == nil {
					// 扫描期间仓库被移除，丢弃这份结果。
					continue
				}
				if scan.err != nil {
					s.treeSignal(scan.id).Set(emptyRoot(vault.Path))
					continue
				}
				root := scan.root
				s.treeSignal(scan.id).Set(&root)
			}
		})
	}()
}

// Reload 从数据库重新读取仓库与已链接文件，并重扫文件树。
//
// 恢复备份之后由 app 调用：内存里的列表先与库对齐，再让 RefreshTrees 在后台
// 重新扫描；打开中的文稿不动，只重算它的 External 标记。
func (s *Service) Reload() {
	ctx := context.Background()
	vaults, err := s.repo.Vaults(ctx)
	if err != nil {
		s.fail(locales.DocsReadFailed(), err)
		return
	}
	links, err := s.repo.Links(ctx)
	if err != nil {
		s.fail(locales.DocsReadFailed(), err)
		return
	}
	if vaults == nil {
		vaults = []Vault{}
	}
	if links == nil {
		links = []LinkedFile{}
	}
	s.publishVaults(vaults)
	s.publishLinks(links)
	s.refreshOpenExternal()
	s.RefreshTrees()
}

// OpenPath 打开一个本地 Markdown 文件。
//
// 参数 path 是文件路径，相对路径会转成绝对路径。读盘在后台 goroutine 里
// 进行；当前文稿有未保存修改时先弹确认框：确认=保存并打开，取消按钮=
// 不保存直接打开，按 Esc 关闭确认框=取消本次打开。
func (s *Service) OpenPath(path string) {
	normalized, err := NormalizePath(path)
	if err != nil {
		s.fail(locales.DocsOpenFailed(), err)
		return
	}
	if !IsMarkdown(normalized) {
		s.fail(locales.DocsOpenFailed(), errors.New(locales.DocsNotMarkdown()))
		return
	}
	s.switchGuard(func() {
		s.openNormalized(normalized)
	})
}

// openNormalized 在后台读取文件内容，读完后在主线程切换当前文稿。
//
// 参数 path 是已经规范化的绝对路径。
func (s *Service) openNormalized(path string) {
	s.beginLoading()
	go func() {
		document, err := readDocument(path)
		s.dispatch(func() {
			s.endLoading()
			if err != nil {
				s.fail(locales.DocsOpenFailed(), err)
				return
			}
			s.setOpen(document, s.computeExternal(document.Path))
			s.touchLink(document.Path)
		})
	}()
}

// NewDocument 在默认文稿目录里新建一篇 Untitled-<序号>.md 并打开。
//
// 当前文稿有未保存修改时先走与 OpenPath 相同的确认流程；新建文件在后台
// goroutine 里完成，完成后刷新文件树。
func (s *Service) NewDocument() {
	s.switchGuard(func() {
		s.createDocument(s.defaultDir, "", true)
	})
}

// CreateDocumentIn 在指定仓库（或默认目录）里新建一篇文稿并打开。
//
// 参数 vaultID 是仓库主键，传空字符串表示默认文稿目录；name 是文件名，
// 会自动补 .md 后缀，重名时在文件名后加 -<序号> 避免覆盖已有文件。
func (s *Service) CreateDocumentIn(vaultID, name string) {
	dir := s.defaultDir
	if vaultID != "" {
		vault := s.vaultByID(vaultID)
		if vault == nil {
			s.fail(locales.DocsCreateFailed(), errors.New(locales.DocsVaultNotFound()))
			return
		}
		dir = vault.Path
	}
	s.switchGuard(func() {
		s.createDocument(dir, name, false)
	})
}

// OpenFileDialog 弹出系统文件对话框选择 Markdown 文件并打开。
//
// 对话框会阻塞，所以在后台 goroutine 里调用；用户取消时什么也不做。
func (s *Service) OpenFileDialog() {
	go func() {
		path, err := platform.PickOpenMarkdown(locales.DocsOpenFile())
		if err != nil {
			s.dispatch(func() { s.fail(locales.DocsOpenFailed(), err) })
			return
		}
		if path == "" {
			return
		}
		s.dispatch(func() { s.OpenPath(path) })
	}()
}

// OpenVaultDialog 弹出文件夹选择框，把选中的文件夹添加为仓库。
//
// 对话框会阻塞，所以在后台 goroutine 里调用；用户取消时什么也不做。
func (s *Service) OpenVaultDialog() {
	go func() {
		path, err := platform.PickFolder(locales.DocsAddVault())
		if err != nil {
			s.dispatch(func() { s.fail(locales.DocsVaultAddFailed(), err) })
			return
		}
		if path == "" {
			return
		}
		s.dispatch(func() { s.addVault(path) })
	}()
}

// RemoveVault 移除一个仓库（只删记录，不删磁盘上的文件）。
//
// 参数 vaultID 是仓库主键；移除前弹确认框，确认后写库、更新列表并重算
// 当前文稿的 External 标记。
func (s *Service) RemoveVault(vaultID string) {
	vault := s.vaultByID(vaultID)
	if vault == nil {
		return
	}
	if s.feedback == nil {
		s.removeVault(vaultID)
		return
	}
	name := vault.Name
	s.feedback.Ask(feedback.Request{
		Title:        locales.DocsVaultRemoveConfirm(name),
		Message:      locales.DocsVaultRemoveMessage(),
		ConfirmLabel: locales.CommonRemove(),
		CancelLabel:  locales.CommonCancel(),
		Danger:       true,
		OnConfirm:    func() { s.removeVault(vaultID) },
	})
}

// Save 把当前文稿内容写回它所在的文件。
//
// 没有打开文稿时返回 false；返回 true 表示已经开始后台保存，结果通过
// 提示与 Dirty 信号反映（保存期间又改了内容时 Dirty 仍为真）。
func (s *Service) Save() bool {
	if s.open.Peek().Path == "" {
		return false
	}
	s.saveCurrent(nil)
	return true
}

// SaveAs 让用户选择位置把当前内容另存为新的 Markdown 文件，保存后打开它。
//
// 对话框与写盘都在后台 goroutine 里完成；用户取消时什么也不做。若新路径
// 在默认目录或某个仓库之外，打开后的文稿仍标记为 External。
func (s *Service) SaveAs() {
	current := s.open.Peek()
	if current.Path == "" {
		return
	}
	go func() {
		path, err := platform.PickSaveMarkdown(locales.DocsSaveAs(), current.Name)
		if err != nil {
			s.dispatch(func() { s.fail(locales.DocsSaveAsFailed(), err) })
			return
		}
		if path == "" {
			return
		}
		normalized, err := NormalizePath(withMarkdownExt(path))
		if err != nil {
			s.dispatch(func() { s.fail(locales.DocsSaveAsFailed(), err) })
			return
		}
		content := current.Content
		if err := writeFileAtomic(normalized, []byte(content)); err != nil {
			s.dispatch(func() { s.fail(locales.DocsSaveAsFailed(), err) })
			return
		}
		s.dispatch(func() {
			document := Document{Path: normalized, Name: DocumentName(normalized), Content: content}
			s.setOpen(document, s.computeExternal(normalized))
			s.success(locales.DocsSaved(), document.Name)
			s.RefreshTrees()
		})
	}()
}

// RenameCurrent 给当前文稿改名：保持在同一目录，并自动补上 .md 扩展名。
//
// 参数 rawName 是用户输入的新文件名（可带或不带 .md）。改名成功返回 true；
// 失败时由 feedback 提示原因并返回 false，调用方可以保持重命名对话框打开。
// 已链接的文件会同步更新链接路径；未保存的修改状态保持不变。
func (s *Service) RenameCurrent(rawName string) bool {
	current := s.open.Peek()
	if current.Path == "" {
		s.fail(locales.DocsRenameFailed(), errors.New(locales.DocsNoOpenDocument()))
		return false
	}
	name := sanitizeFileName(strings.TrimSpace(rawName))
	if name == "" {
		s.fail(locales.DocsRenameFailed(), errors.New(locales.DocsRenameEmpty()))
		return false
	}
	name = withMarkdownExt(name)
	dir := filepath.Dir(current.Path)
	target := filepath.Join(dir, name)
	if samePath(target, current.Path) {
		return true
	}
	if _, err := os.Stat(target); err == nil {
		s.fail(locales.DocsRenameFailed(), errors.New(locales.DocsRenameExists()))
		return false
	}
	if err := os.Rename(current.Path, target); err != nil {
		s.fail(locales.DocsRenameFailed(), err)
		return false
	}

	// 文件如果已经链接到 FlowLog，链接也要指向新路径，否则侧边栏会指向旧文件。
	if link := s.linkByPath(current.Path); link != nil {
		ctx := context.Background()
		_ = s.repo.RemoveLink(ctx, link.ID)
		updated := LinkedFile{
			ID: link.ID, Path: target, AddedAt: link.AddedAt, LastOpenedAt: time.Now(),
		}
		if err := s.repo.AddLink(ctx, updated); err == nil {
			next := append([]LinkedFile{}, s.linkList...)
			for index := range next {
				if next[index].ID == link.ID {
					next[index] = updated
				}
			}
			s.publishLinks(next)
		}
	}

	document := Document{Path: target, Name: DocumentName(target), Content: current.Content}
	s.open.Set(OpenFile{
		Path:     document.Path,
		Name:     document.Name,
		Content:  document.Content,
		Dirty:    current.Dirty,
		External: s.computeExternal(target),
	})
	s.success(locales.CommonUpdated(), document.Name)
	s.RefreshTrees()
	return true
}

// LinkCurrent 把当前文稿加入已链接文件列表并持久化，重启后仍然显示。
//
// 链接只记录路径，不复制文件内容；已经链接过的文件不会重复添加。
func (s *Service) LinkCurrent() {
	current := s.open.Peek()
	if current.Path == "" {
		s.fail(locales.DocsLinkFailed(), errors.New(locales.DocsNoOpenDocument()))
		return
	}
	if s.linkByPath(current.Path) != nil {
		s.fail(locales.DocsLinkFailed(), errors.New(locales.DocsLinkDuplicate()))
		return
	}
	now := time.Now()
	link := LinkedFile{ID: utils.NewID(), Path: current.Path, AddedAt: now, LastOpenedAt: now}
	if err := s.repo.AddLink(context.Background(), link); err != nil {
		s.fail(locales.DocsLinkFailed(), localizeDuplicate(err))
		return
	}
	next := append([]LinkedFile{}, s.linkList...)
	next = append(next, link)
	s.publishLinks(next)
	s.success(locales.DocsLinked(), current.Name)
}

// Unlink 取消链接一个文件。
//
// 参数 path 是文件路径；找不到对应链接时什么也不做。
func (s *Service) Unlink(path string) {
	normalized, err := NormalizePath(path)
	if err != nil {
		return
	}
	link := s.linkByPath(normalized)
	if link == nil {
		return
	}
	if err := s.repo.RemoveLink(context.Background(), link.ID); err != nil {
		s.fail(locales.DocsUnlinkFailed(), err)
		return
	}
	next := make([]LinkedFile, 0, len(s.linkList))
	for _, item := range s.linkList {
		if item.ID != link.ID {
			next = append(next, item)
		}
	}
	s.publishLinks(next)
	s.success(locales.DocsUnlinked(), DocumentName(link.Path))
}

// UpdateContent 由编辑器在内容变化时调用：记录新内容并标记为未保存。
//
// 参数 content 是编辑器里的完整 Markdown 文本；没有打开文稿时忽略。
func (s *Service) UpdateContent(content string) {
	current := s.open.Peek()
	if current.Path == "" || current.Content == content {
		return
	}
	current.Content = content
	current.Dirty = true
	s.open.Set(current)
}

// TogglePreview 在阅读视图与源码视图之间切换。
func (s *Service) TogglePreview() {
	s.preview.Set(!s.preview.Peek())
}

// SetPreview 设置视图模式：true 为阅读视图，false 为源码视图。
//
// 参数 preview 为真时切到阅读视图；界面上的分段控件用它同步选中项。
func (s *Service) SetPreview(preview bool) {
	if s.preview.Peek() == preview {
		return
	}
	s.preview.Set(preview)
}

// OpenDroppedFile 从拖进窗口的路径里挑第一个 Markdown 文件打开。
//
// 参数 paths 是系统拖放给出的绝对路径列表；非 Markdown 文件、文件夹与读不到
// 的路径会被忽略。检查在后台 goroutine 里完成，界面线程不碰磁盘。
func (s *Service) OpenDroppedFile(paths []string) {
	candidates := append([]string{}, paths...)
	go func() {
		for _, path := range candidates {
			if !IsMarkdown(path) {
				continue
			}
			info, err := os.Stat(path)
			if err != nil || info.IsDir() {
				continue
			}
			normalized, err := NormalizePath(path)
			if err != nil {
				continue
			}
			s.dispatch(func() { s.OpenPath(normalized) })
			return
		}
	}()
}

// RevealCurrent 在系统文件管理器中显示当前文稿。
func (s *Service) RevealCurrent() {
	s.RevealFile(s.open.Peek().Path)
}

// RevealFile 在系统文件管理器中显示指定文件。
//
// 参数 path 是文件路径；空路径什么也不做。系统调用放在后台 goroutine 里，
// 不阻塞界面线程。
func (s *Service) RevealFile(path string) {
	if path == "" {
		return
	}
	target := path
	go platform.ShowInFolder(target)
}

// Close 关闭当前文稿。
//
// 有未保存修改时先弹确认框：确认=保存并关闭，取消按钮=不保存关闭，
// 按 Esc 关闭确认框=取消本次关闭。
func (s *Service) Close() {
	if s.open.Peek().Path == "" {
		return
	}
	s.switchGuard(func() {
		s.open.Set(OpenFile{})
	})
}

// IsLinked 报告路径是否已经在已链接文件列表里。
//
// 参数 path 可以是相对路径；路径比较在 Windows 上不区分大小写。
func (s *Service) IsLinked(path string) bool {
	normalized, err := NormalizePath(path)
	if err != nil {
		return false
	}
	return s.linkByPath(normalized) != nil
}

// IsInVault 报告路径是否在某个已添加的仓库目录里（不含默认文稿目录）。
//
// 参数 path 可以是相对路径；判断按目录前缀进行，等于仓库目录也算在里面。
func (s *Service) IsInVault(path string) bool {
	normalized, err := NormalizePath(path)
	if err != nil {
		return false
	}
	for _, vault := range s.vaultList {
		if withinDir(normalized, vault.Path) {
			return true
		}
	}
	return false
}

// treeSignal 返回仓库对应的文件树信号，没有就创建。
//
// 参数 vaultID 是仓库主键；未知仓库得到空指针信号，方便界面统一处理。
func (s *Service) treeSignal(vaultID string) *ui.Signal[*Node] {
	if signal, ok := s.vaultTrees[vaultID]; ok {
		return signal
	}
	var root *Node
	if vault := s.vaultByID(vaultID); vault != nil {
		root = emptyRoot(vault.Path)
	}
	signal := ui.NewSignal[*Node](root)
	s.vaultTrees[vaultID] = signal
	return signal
}

// vaultByID 按主键找仓库，返回内存快照里的地址；找不到返回 nil。
func (s *Service) vaultByID(id string) *Vault {
	for index := range s.vaultList {
		if s.vaultList[index].ID == id {
			return &s.vaultList[index]
		}
	}
	return nil
}

// vaultByPath 按路径找仓库，找不到返回 nil；Windows 上路径比较不区分大小写。
func (s *Service) vaultByPath(path string) *Vault {
	for index := range s.vaultList {
		if samePath(s.vaultList[index].Path, path) {
			return &s.vaultList[index]
		}
	}
	return nil
}

// linkByPath 按路径找已链接文件，找不到返回 nil。
func (s *Service) linkByPath(path string) *LinkedFile {
	for index := range s.linkList {
		if samePath(s.linkList[index].Path, path) {
			return &s.linkList[index]
		}
	}
	return nil
}

// publishVaults 把新的仓库列表写进内存快照与信号。
func (s *Service) publishVaults(vaults []Vault) {
	if vaults == nil {
		vaults = []Vault{}
	}
	s.vaultList = vaults
	s.vaults.Set(vaults)
}

// publishLinks 把新的已链接文件列表写进内存快照与信号。
func (s *Service) publishLinks(links []LinkedFile) {
	if links == nil {
		links = []LinkedFile{}
	}
	s.linkList = links
	s.links.Set(links)
}

// addVault 把文件夹添加为仓库：先写库，成功后更新信号并重扫文件树。
//
// 参数 path 是文件夹路径（相对路径会转成绝对路径）。
func (s *Service) addVault(path string) {
	normalized, err := NormalizePath(path)
	if err != nil {
		s.fail(locales.DocsVaultAddFailed(), err)
		return
	}
	if s.vaultByPath(normalized) != nil {
		s.fail(locales.DocsVaultAddFailed(), errors.New(locales.DocsVaultDuplicate()))
		return
	}
	vault := Vault{
		ID:      utils.NewID(),
		Path:    normalized,
		Name:    DocumentName(normalized),
		AddedAt: time.Now(),
	}
	if err := s.repo.AddVault(context.Background(), vault); err != nil {
		s.fail(locales.DocsVaultAddFailed(), localizeDuplicate(err))
		return
	}
	next := append([]Vault{}, s.vaultList...)
	next = append(next, vault)
	s.publishVaults(next)
	s.refreshOpenExternal()
	s.success(locales.DocsVaultAdded(), vault.Name)
	s.RefreshTrees()
}

// removeVault 删除仓库记录并更新信号；磁盘文件保持不动。
//
// 参数 vaultID 是仓库主键。
func (s *Service) removeVault(vaultID string) {
	if s.vaultByID(vaultID) == nil {
		return
	}
	if err := s.repo.RemoveVault(context.Background(), vaultID); err != nil {
		s.fail(locales.DocsVaultRemoveFailed(), err)
		return
	}
	next := make([]Vault, 0, len(s.vaultList))
	removedName := ""
	for _, vault := range s.vaultList {
		if vault.ID == vaultID {
			removedName = vault.Name
			continue
		}
		next = append(next, vault)
	}
	s.publishVaults(next)
	delete(s.vaultTrees, vaultID)
	s.refreshOpenExternal()
	s.success(locales.DocsVaultRemoved(), removedName)
	s.RefreshTrees()
}

// createDocument 在后台新建文稿文件，完成后回到主线程打开并刷新文件树。
//
// 参数 dir 是目标目录；requestedName 是期望的文件名（不含目录）；numbered
// 为真时总用 Untitled-<序号>.md，否则对重名文件加 -<序号>。
func (s *Service) createDocument(dir, requestedName string, numbered bool) {
	s.beginLoading()
	go func() {
		path, err := createFile(dir, requestedName, numbered)
		s.dispatch(func() {
			s.endLoading()
			if err != nil {
				s.fail(locales.DocsCreateFailed(), err)
				return
			}
			document := Document{Path: path, Name: DocumentName(path), Content: ""}
			s.setOpen(document, s.computeExternal(path))
			s.success(locales.DocsCreated(), document.Name)
			s.RefreshTrees()
		})
	}()
}

// setOpen 把读到的文稿设为当前文稿，并重置未保存标记。
//
// 参数 document 是读出来的文稿；external 表示它是否在默认目录与仓库之外。
func (s *Service) setOpen(document Document, external bool) {
	s.open.Set(OpenFile{
		Path:     document.Path,
		Name:     document.Name,
		Content:  document.Content,
		Dirty:    false,
		External: external,
	})
}

// saveCurrent 在后台把当前内容写回文件，成功后回到主线程清除 Dirty 标记。
//
// 参数 then 是保存成功后要在主线程执行的回调，可为 nil；保存失败时只弹
// 错误提示，不再执行回调，避免在文件没写成功时切换走。
func (s *Service) saveCurrent(then func()) {
	current := s.open.Peek()
	if current.Path == "" {
		if then != nil {
			then()
		}
		return
	}
	path, content := current.Path, current.Content
	go func() {
		err := writeFileAtomic(path, []byte(content))
		s.dispatch(func() {
			if err != nil {
				s.fail(locales.DocsSaveFailed(), err)
				return
			}
			latest := s.open.Peek()
			if latest.Path == path && latest.Content == content {
				latest.Dirty = false
				s.open.Set(latest)
			}
			s.success(locales.DocsSaved(), current.Name)
			if then != nil {
				then()
			}
		})
	}()
}

// touchLink 在打开已链接文件时更新它的最近打开时间；写库失败不打扰用户。
//
// 参数 path 是刚打开的绝对路径。
func (s *Service) touchLink(path string) {
	link := s.linkByPath(path)
	if link == nil {
		return
	}
	now := time.Now()
	if err := s.repo.TouchLink(context.Background(), link.ID, now); err != nil {
		return
	}
	next := append([]LinkedFile{}, s.linkList...)
	for index := range next {
		if next[index].ID == link.ID {
			next[index].LastOpenedAt = now
			break
		}
	}
	s.publishLinks(next)
}

// computeExternal 报告路径是否在默认目录与全部仓库之外。
//
// 参数 path 是规范化后的绝对路径。
func (s *Service) computeExternal(path string) bool {
	return !withinDir(path, s.defaultDir) && !s.IsInVault(path)
}

// refreshOpenExternal 在仓库列表变化后重算当前文稿的 External 标记。
func (s *Service) refreshOpenExternal() {
	current := s.open.Peek()
	if current.Path == "" {
		return
	}
	external := s.computeExternal(current.Path)
	if external == current.External {
		return
	}
	current.External = external
	s.open.Set(current)
}

// switchGuard 在替换或关闭当前文稿前处理未保存的修改。
//
// 参数 next 是用户决定之后要继续执行的动作。没有未保存修改时直接执行
// next；否则弹确认框：确认按钮先保存再执行 next，取消按钮放弃修改直接
// 执行 next，按 Esc 关闭确认框表示取消本次操作（next 不执行）。
func (s *Service) switchGuard(next func()) {
	current := s.open.Peek()
	if current.Path == "" || !current.Dirty || s.feedback == nil {
		next()
		return
	}
	pending := &pendingSwitch{next: next}
	s.pending = pending
	s.feedback.Ask(feedback.Request{
		Title:        locales.DocsUnsavedTitle(),
		Message:      locales.DocsUnsavedMessage(current.Name),
		ConfirmLabel: locales.DocsSaveAndContinue(),
		CancelLabel:  locales.DocsDiscard(),
		OnConfirm:    func() { s.resolveSwitch(pending, true) },
		OnCancel:     func() { s.resolveSwitch(pending, false) },
	})
}

// resolveSwitch 执行「有未保存修改」确认框的结果。
//
// 参数 pending 是发起确认时的切换动作；save 为真时先保存，成功后再继续。
// 确认框被关闭（Esc）时不会走到这里；如果期间又发起了新的切换，旧回调
// 通过指针比较失效，不会误执行。
func (s *Service) resolveSwitch(pending *pendingSwitch, save bool) {
	if s.pending != pending {
		return
	}
	s.pending = nil
	if !save {
		pending.next()
		return
	}
	s.saveCurrent(pending.next)
}

// beginLoading 记录一个后台任务开始，把 Loading 信号置真。
func (s *Service) beginLoading() {
	s.loadingCount++
	s.loading.Set(true)
}

// endLoading 记录一个后台任务结束；全部结束后把 Loading 信号复位。
func (s *Service) endLoading() {
	if s.loadingCount > 0 {
		s.loadingCount--
	}
	s.loading.Set(s.loadingCount > 0)
}

// dispatch 把一个改动界面状态的函数送回主线程执行。
//
// 参数 fn 是要执行的回调；构造时没有提供 post 时直接执行（测试用）。
func (s *Service) dispatch(fn func()) {
	if s.post == nil {
		fn()
		return
	}
	s.post(fn)
}

// fail 弹一条错误提示；feedback 为空或 err 为空时什么也不做。
func (s *Service) fail(title string, err error) {
	if s.feedback == nil || err == nil {
		return
	}
	s.feedback.Error(title, err.Error())
}

// success 弹一条成功提示；feedback 为空时什么也不做。
func (s *Service) success(title, description string) {
	if s.feedback == nil {
		return
	}
	s.feedback.Success(title, description)
}

// localizeDuplicate 把数据仓库返回的重复路径错误换成当前界面语言的提示。
//
// 参数 err 是 Repository 返回的错误；仓库或链接路径重复时返回对应文案，
// 其他错误原样返回，交给调用方显示原始原因。
func localizeDuplicate(err error) error {
	switch {
	case errors.Is(err, errVaultExists):
		return errors.New(locales.DocsVaultDuplicate())
	case errors.Is(err, errLinkExists):
		return errors.New(locales.DocsLinkDuplicate())
	}
	return err
}

// readDocument 从磁盘读取一篇文稿。
//
// 参数 path 是文件的绝对路径；返回的 Document 带文件名。
func readDocument(path string) (Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, fmt.Errorf("读取文件 %s: %w", path, err)
	}
	return Document{Path: path, Name: DocumentName(path), Content: string(data)}, nil
}

// createFile 在磁盘上新建一个空的 Markdown 文件，返回它的绝对路径。
//
// 参数 dir 是目标目录，不存在时会创建；name 是期望的文件名，为空时用
// Untitled-<序号>.md；numbered 为真时总用 Untitled-<序号>.md。
// 用「不存在才创建」的独占方式写入，不会覆盖已有文件。
func createFile(dir, name string, numbered bool) (string, error) {
	root, err := NormalizePath(dir)
	if err != nil {
		return "", fmt.Errorf("解析文稿目录: %w", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", fmt.Errorf("创建文稿目录 %s: %w", root, err)
	}

	cleaned := sanitizeFileName(name)
	if numbered || cleaned == "" {
		for number := 1; number <= maxUntitledIndex; number++ {
			candidate := filepath.Join(root, fmt.Sprintf("Untitled-%d.md", number))
			created, err := createEmptyFile(candidate)
			if err != nil {
				return "", err
			}
			if created {
				return candidate, nil
			}
		}
		return "", errors.New("未命名文稿数量已达上限")
	}

	fileName := withMarkdownExt(cleaned)
	extension := filepath.Ext(fileName)
	baseName := strings.TrimSuffix(fileName, extension)
	for number := 1; number <= maxUntitledIndex; number++ {
		candidate := filepath.Join(root, fileName)
		if number > 1 {
			candidate = filepath.Join(root, fmt.Sprintf("%s-%d%s", baseName, number, extension))
		}
		created, err := createEmptyFile(candidate)
		if err != nil {
			return "", err
		}
		if created {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("同名文稿数量已达上限: %s", fileName)
}

// createEmptyFile 以「不存在才创建」的方式新建一个空文件。
//
// 返回 true 表示创建成功；文件已存在时返回 false 与 nil，调用方换名字再试。
func createEmptyFile(path string) (bool, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		return false, fmt.Errorf("新建文件 %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return false, fmt.Errorf("新建文件 %s: %w", path, err)
	}
	return true, nil
}

// writeFileAtomic 先写同目录临时文件再改名替换目标文件，尽量保证要么写完整
// 要么保留旧内容；改名失败（目标被占用等）时退回直接覆盖写入。
//
// 参数 path 是目标文件的绝对路径；data 是完整内容。父目录不存在时先创建。
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建目录 %s: %w", dir, err)
	}
	temp, err := os.CreateTemp(dir, ".flowlog-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时文件: %w", err)
	}
	tempPath := temp.Name()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		_ = os.Remove(tempPath)
		return fmt.Errorf("写入 %s: %w", path, err)
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("写入 %s: %w", path, err)
	}
	// 权限设置失败不致命（Windows 上文件模式基本不生效），继续改名。
	_ = os.Chmod(tempPath, 0o644)
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		if writeErr := os.WriteFile(path, data, 0o644); writeErr != nil {
			return fmt.Errorf("写入 %s: %w", path, writeErr)
		}
	}
	return nil
}

// sanitizeFileName 把用户输入的文件名清理成各平台都能落盘的名字。
//
// 参数 name 是用户输入的文件名；目录分隔符与 Windows 不允许的字符换成
// 连字符，去掉首尾空白与结尾的点。返回空字符串表示没有可用字符（或以 "."
// 开头，会被文件树当隐藏文件跳过），调用方应改用默认名字。
func sanitizeFileName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	invalid := `<>:"/\|?*`
	var builder strings.Builder
	for _, char := range trimmed {
		if char < 0x20 || strings.ContainsRune(invalid, char) {
			builder.WriteRune('-')
			continue
		}
		builder.WriteRune(char)
	}
	cleaned := strings.TrimRight(strings.TrimSpace(builder.String()), ". ")
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".") {
		return ""
	}
	return cleaned
}

// withMarkdownExt 把文件名统一成 .md 结尾：已有 .md / .markdown 保持不变，
// 其他扩展名换成 .md，没有扩展名就补上。
func withMarkdownExt(name string) string {
	if IsMarkdown(name) {
		return name
	}
	extension := filepath.Ext(name)
	if extension != "" {
		name = strings.TrimSuffix(name, extension)
	}
	return name + ".md"
}

// samePath 比较两个绝对路径是否指向同一位置；Windows 上不区分大小写。
func samePath(left, right string) bool {
	if left == right {
		return true
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(left, right)
	}
	return false
}

// withinDir 报告 path 是否位于 dir 目录之内（等于 dir 也算）。
//
// 参数 path 与 dir 都应是清理过的绝对路径。
func withinDir(path, dir string) bool {
	cleanPath := filepath.Clean(path)
	cleanDir := filepath.Clean(dir)
	if samePath(cleanPath, cleanDir) {
		return true
	}
	prefix := cleanDir
	if !strings.HasSuffix(prefix, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(strings.ToLower(cleanPath), strings.ToLower(prefix))
	}
	return strings.HasPrefix(cleanPath, prefix)
}
