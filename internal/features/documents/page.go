package documents

import (
	"path/filepath"

	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// pageState 是文稿页里跨帧保留的状态：文件树选中项、编辑缓冲区与视图开关。
//
// MyGo 的视图只运行一次，所以这些对象在 Page 里创建一次，靠信号与 Watch
// 把服务状态同步进来；它们只在主线程读写。
type pageState struct {
	// selectedPath 绑定文件树的选中项（文件绝对路径）。
	selectedPath *ui.Signal[string]
	// viewIndex 绑定阅读/源码分段控件：0 为阅读视图，1 为源码视图。
	viewIndex *ui.Signal[int]
	// dropActive 表示有文件正拖在内容区上方，用于画高亮边框。
	dropActive *ui.Signal[bool]
	// editorBuffer 是源码视图的编辑缓冲区，切换文稿时用 Reset 换内容。
	editorBuffer *editor.Buffer
	// editorState 是源码编辑器的状态：行号、字体、软换行等选项。
	editorState *editor.State
	// markdownOptions 是阅读视图的选项，页面创建时构造一次。
	markdownOptions *markdown.Options
	// focusSource 是当前源码视图的焦点入口；源码视图没挂载时为 nil。
	focusSource func()
	// bufferPath 是缓冲区当前对应的文稿路径，用于过滤切换文稿时的旧编辑事件。
	bufferPath string
	// renameOpen 控制“重命名”弹窗的显示。
	renameOpen *ui.Signal[bool]
	// renameDraft 是重命名弹窗里的文件名草稿。
	renameDraft *ui.Signal[string]
}

// Page 返回文稿模式的整块内容：左侧文件树侧边栏，右侧编辑/阅读区。
//
// 参数 service 是文稿服务。标题栏与模式切换由 workspace 外壳负责，这里只画
// 标题栏以下的区域，并铺满可用空间。
func Page(service *Service) ui.Element {
	state := newPageState(service)
	page := ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start),
		s.Background(design.PaletteOf().Background),
	)
	page.Children(func() {
		sidebarPane(service, state)
		contentPane(service, state)
	})
	renameDialog(service, state)
	return page
}

// viewIndexOf 把“是否阅读视图”换算成分段控件的下标：0 阅读、1 源码。
//
// 参数 preview 为真表示阅读视图。
func viewIndexOf(preview bool) int {
	if preview {
		return 0
	}
	return 1
}

// newPageState 创建文稿页状态，并注册服务信号到编辑缓冲区的同步逻辑。
//
// 参数 service 是文稿服务；返回的状态后续传给侧边栏与编辑区使用。
func newPageState(service *Service) *pageState {
	state := &pageState{
		selectedPath: ui.NewSignal(""),
		viewIndex:    ui.NewSignal(viewIndexOf(service.Preview().Peek())),
		dropActive:   ui.NewSignal(false),
		renameOpen:   ui.NewSignal(false),
		renameDraft:  ui.NewSignal(""),
		editorBuffer: editor.NewBuffer(""),
	}
	state.editorState = &editor.State{
		Buffer:      state.editorBuffer,
		LineNumbers: editor.LineNumbersOn,
		Font:        editor.Font{Size: design.FontBody},
		SoftWrap:    true,
	}
	// 阅读视图的链接交给系统浏览器打开；图片相对于当前文稿所在目录读取。
	state.markdownOptions = &markdown.Options{
		OnLink: func(url string) {
			_ = platform.OpenURL(url)
		},
		LoadImage: func(url string) (ui.ImageSource, error) {
			return markdown.FileImages(filepath.Dir(service.Open().Peek().Path))(url)
		},
	}
	state.watchService(service)
	return state
}

// watchService 注册文稿服务与编辑器之间的同步。
//
// 参数 service 是文稿服务。同步只写信号与缓冲区，不直接改服务内存：
//   - 文稿路径变化：重置缓冲区内容、语言、选区与滚动，把焦点送回源码编辑器；
//   - 缓冲区内容变化：写回服务（只在缓冲区仍对应当前文稿时，避免切换瞬间
//     把上一篇的内容写进新文稿）；
//   - 服务保存成功（Dirty 复位）：清掉缓冲区的已修改标记；
//   - 阅读/源码开关与分段控件双向同步。
func (state *pageState) watchService(service *Service) {
	ui.Watch(func() string {
		return service.Open().Get().Path
	}, func(path, previous string) {
		state.bufferPath = path
		current := service.Open().Peek()
		state.editorBuffer.Reset(current.Content)
		state.editorBuffer.SetLanguage(editor.LanguageFor(path))
		state.editorState.SetSelections(editor.Selection{})
		state.editorState.SetScrollX(0)
		state.editorState.SetScrollY(0)
		state.selectedPath.Set(path)
		if state.focusSource != nil {
			state.focusSource()
		}
	})

	ui.Watch(func() uint64 {
		return state.editorState.Version()
	}, func(version, previous uint64) {
		if state.bufferPath != service.Open().Peek().Path {
			return
		}
		service.UpdateContent(state.editorBuffer.String())
	})

	ui.Watch(func() bool {
		return service.Open().Get().Dirty
	}, func(dirty, previous bool) {
		if !dirty {
			state.editorBuffer.MarkSaved()
		}
	})

	ui.Watch(func() bool {
		return service.Preview().Get()
	}, func(preview, previous bool) {
		index := 0
		if !preview {
			index = 1
		}
		if state.viewIndex.Peek() != index {
			state.viewIndex.Set(index)
		}
	})

	ui.Watch(func() int {
		return state.viewIndex.Get()
	}, func(index, previous int) {
		service.SetPreview(index == 0)
	})
}

// contentPane 返回右侧内容区：没有打开文稿时是空状态，否则是编辑器。
//
// 参数 service 是文稿服务，state 是页面状态。整块内容区同时是文件拖放目标：
// 拖动经过时画主色边框，放下后打开第一个 Markdown 文件。
func contentPane(service *Service, state *pageState) ui.Element {
	palette := design.PaletteOf()
	content := ui.Column().Style(
		s.Grow(1), s.Height(s.Fill), s.Width(s.Fill), s.MinWidth(0),
		s.BorderWidth(2),
		s.Dynamic(func() s.Attr {
			if state.dropActive.Get() {
				return s.BorderColor(palette.Primary)
			}
			return s.BorderColor(s.RGBA(0, 0, 0, 0))
		}),
	)
	content.OnFileDragOver(func(over bool) {
		state.dropActive.Set(over)
	})
	content.OnFileDrop(func(paths []string) {
		state.dropActive.Set(false)
		service.OpenDroppedFile(paths)
	})
	content.Children(func() {
		ui.Show(func() bool {
			return service.Open().Get().Path == ""
		}, func() {
			emptyContent(service)
		}, func() {
			editorPane(service, state)
		})
	})
	return content
}

// emptyContent 返回没有打开文稿时的引导：图标、标题、按钮与拖放提示。
//
// 参数 service 是文稿服务，按钮分别连到新建文稿、打开文件与添加仓库。
func emptyContent(service *Service) ui.Element {
	palette := design.PaletteOf()
	column := ui.Column().Style(
		s.Grow(1), s.Height(s.Fill), s.Width(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(14), s.Padding(24),
	)
	column.Children(func() {
		components.EmptyState(
			icon.Documents,
			locales.DocsEmptyTitle(),
			locales.DocsEmptyHint(),
			locales.DocsNewDocument(),
			service.NewDocument,
		)
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			components.OutlinedButton("docs-empty-open", locales.DocsOpenFile(), icon.FolderOpen, service.OpenFileDialog)
			components.OutlinedButton("docs-empty-vault", locales.DocsNewVault(), icon.FolderPlus, service.OpenVaultDialog)
		})
		ui.Text(locales.DocsEmptyDropHint()).Style(
			s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
			s.TextAlign(s.Center), s.SingleLine(true),
		)
	})
	return column
}
