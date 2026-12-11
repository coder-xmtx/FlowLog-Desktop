package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"flowlog-desktop/internal/features/documents"
	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/features/studylog"
	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 备份格式版本。0.7.0 起数据结构重新设计，不兼容 0.6.x 的备份（format=3）。
const backupFormat = 1

// backupData 是导出的备份文件内容：一个 JSON 文件带走全部数据。
type backupData struct {
	// App 固定是 "FlowLog"，用来识别备份文件。
	App string `json:"app"`
	// Format 是备份格式版本。
	Format int `json:"format"`
	// Version 是导出时的应用版本。
	Version string `json:"version"`
	// ExportedAt 是导出时刻。
	ExportedAt time.Time `json:"exportedAt"`
	// Settings 是应用设置。
	Settings settings.Settings `json:"settings"`
	// Studylog 是全部学记条目。
	Studylog []studylog.Entry `json:"studylog"`
	// Journal 是全部随笔。
	Journal []journal.Entry `json:"journal"`
	// Todos 是全部待办。
	Todos []todo.Todo `json:"todos"`
	// Documents 是文稿仓库与已链接文件。
	Documents documentsBackup `json:"documents"`
}

// documentsBackup 是文稿功能的备份内容。
type documentsBackup struct {
	// Vaults 是用户添加的文稿仓库。
	Vaults []documents.Vault `json:"vaults"`
	// Links 是链接到 FlowLog 的外部文件。
	Links []documents.LinkedFile `json:"links"`
}

// BackupSeq 在每次备份后加一，设置页据此重算备份状态。
func (a *App) BackupSeq() *ui.Signal[int] { return a.backupSeq }

// ExportBackup 选择位置并导出一份 JSON 备份。
func (a *App) ExportBackup() {
	go func() {
		path, err := platform.PickSaveAnyFile(
			locales.SettingsBackupExportTitle(),
			"flowlog-backup-"+utils.Today()+".json",
			[]mygo.FileFilter{{Name: locales.SettingsBackupJson(), Extensions: []string{"json"}}},
		)
		if err != nil {
			a.Post(func() { a.Feedback.Error(locales.CommonErrorSaveDialogOpen(), err.Error()) })
			return
		}
		if path == "" {
			return
		}
		data, err := a.collectBackup()
		if err != nil {
			a.Post(func() { a.Feedback.Error(locales.SettingsBackupExportFailed(), err.Error()) })
			return
		}
		if err := writeFileAtomic(path, data); err != nil {
			a.Post(func() { a.Feedback.Error(locales.SettingsBackupExportFailed(), err.Error()) })
			return
		}
		a.Post(func() { a.Feedback.Success(locales.SettingsBackupExported(), path) })
	}()
}

// RestoreBackup 让用户选择备份文件，确认后替换全部数据。
func (a *App) RestoreBackup() {
	go func() {
		path, err := platform.PickOpenFile(
			locales.SettingsBackupChooseTitle(),
			[]mygo.FileFilter{{Name: locales.SettingsBackupJson(), Extensions: []string{"json"}}},
		)
		if err != nil {
			a.Post(func() { a.Feedback.Error(locales.CommonErrorDialogOpen(), err.Error()) })
			return
		}
		if path == "" {
			return
		}
		backup, err := readBackup(path)
		if err != nil {
			a.Post(func() { a.Feedback.Error(locales.SettingsBackupNotFlowlog(), err.Error()) })
			return
		}
		a.Post(func() {
			a.Feedback.Ask(feedback.Request{
				Title:        locales.SettingsBackupRestoreConfirm(),
				Message:      locales.SettingsBackupRestoreMessage(countDays(backup.Studylog), len(backup.Todos)),
				ConfirmLabel: locales.CommonRestore(),
				CancelLabel:  locales.CommonCancel(),
				OnConfirm:    func() { go a.restoreBackup(backup) },
			})
		})
	}()
}

// autoBackup 在启动时补一份当天的自动备份。
//
// 每天只在第一次启动时备份；失败只弹一条错误提示，不打断启动。
func (a *App) autoBackup() {
	state := a.Settings.Settings().Peek()
	if !state.AutoBackup {
		return
	}
	dir, err := platform.BackupsDir()
	if err != nil {
		return
	}
	if !backupDue(dir, time.Now()) {
		return
	}
	if err := a.writeBackup(dir, "flowlog-auto-"); err != nil {
		a.Feedback.Error(locales.SettingsBackupAutoFailed(), err.Error())
		return
	}
	_ = pruneBackups(dir, state.BackupKeep)
	a.bumpBackupSeq()
}

// BackupNow 立即备份一次，并把结果告诉用户。
func (a *App) BackupNow() {
	state := a.Settings.Settings().Peek()
	go func() {
		dir, err := platform.BackupsDir()
		if err != nil {
			a.Post(func() { a.Feedback.Error(locales.SettingsBackupFailed(), err.Error()) })
			return
		}
		if err := a.writeBackup(dir, "flowlog-auto-"); err != nil {
			a.Post(func() { a.Feedback.Error(locales.SettingsBackupFailed(), err.Error()) })
			return
		}
		_ = pruneBackups(dir, state.BackupKeep)
		a.Post(func() {
			a.bumpBackupSeq()
			a.Feedback.Success(locales.CommonBackedUp(), "")
		})
	}()
}

// bumpBackupSeq 通知设置页：备份目录里的内容变了。
func (a *App) bumpBackupSeq() {
	a.backupSeq.Set(a.backupSeq.Peek() + 1)
}

// BackupStatus 描述最近一份备份，给设置页显示。
func (a *App) BackupStatus() string {
	dir, err := platform.BackupsDir()
	if err != nil {
		return locales.SettingsBackupNone()
	}
	latest, ok := latestBackup(dir)
	if !ok {
		return locales.SettingsBackupNone()
	}
	return locales.SettingsBackupLast(
		latest.ModTime.Format(utils.ShortDateTimeLayout()) + " · " + utils.FormatSize(latest.Size),
	)
}

// collectBackup 读出全部数据，序列化成备份文件的字节。
func (a *App) collectBackup() ([]byte, error) {
	ctx := context.Background()
	studyEntries, err := a.repositories.studylog.All(ctx)
	if err != nil {
		return nil, err
	}
	journalEntries, err := a.repositories.journal.All(ctx)
	if err != nil {
		return nil, err
	}
	todos, err := a.repositories.todo.All(ctx)
	if err != nil {
		return nil, err
	}
	vaults, err := a.repositories.documents.Vaults(ctx)
	if err != nil {
		return nil, err
	}
	links, err := a.repositories.documents.Links(ctx)
	if err != nil {
		return nil, err
	}
	backup := backupData{
		App:        "FlowLog",
		Format:     backupFormat,
		Version:    a.AppVersion(),
		ExportedAt: time.Now(),
		Settings:   a.Settings.Settings().Peek(),
		Studylog:   studyEntries,
		Journal:    journalEntries,
		Todos:      todos,
		Documents:  documentsBackup{Vaults: vaults, Links: links},
	}
	return json.MarshalIndent(backup, "", "  ")
}

// readBackup 读取并校验备份文件。
//
// 参数 path 是备份文件路径；不是本版本的备份时返回可直接展示的错误。
func readBackup(path string) (*backupData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var backup backupData
	if err := json.Unmarshal(data, &backup); err != nil {
		return nil, fmt.Errorf("%s", locales.SettingsBackupNotFlowlog())
	}
	if backup.App != "FlowLog" {
		return nil, fmt.Errorf("%s", locales.SettingsBackupNotFlowlog())
	}
	if backup.Format != backupFormat {
		return nil, fmt.Errorf("%s", locales.SettingsBackupOldFormat())
	}
	return &backup, nil
}

// restoreBackup 用备份替换全部数据，并刷新各服务的内存状态。
//
// 参数 backup 是已经校验过的备份。覆盖之前先自动存一份“恢复前”的备份。
func (a *App) restoreBackup(backup *backupData) {
	dir, err := platform.BackupsDir()
	if err != nil {
		a.Post(func() { a.Feedback.Error(locales.SettingsBackupBeforeRestoreFailed(), err.Error()) })
		return
	}
	if err := a.writeBackup(dir, "flowlog-before-restore-"); err != nil {
		a.Post(func() { a.Feedback.Error(locales.SettingsBackupBeforeRestoreFailed(), err.Error()) })
		return
	}

	ctx := context.Background()
	if err := a.repositories.studylog.ReplaceAll(ctx, backup.Studylog); err != nil {
		a.Post(func() { a.Feedback.Error(locales.SettingsBackupRestoreFailed(), err.Error()) })
		return
	}
	if err := a.repositories.journal.ReplaceAll(ctx, backup.Journal); err != nil {
		a.Post(func() { a.Feedback.Error(locales.SettingsBackupRestoreFailed(), err.Error()) })
		return
	}
	if err := a.repositories.todo.ReplaceAll(ctx, backup.Todos); err != nil {
		a.Post(func() { a.Feedback.Error(locales.SettingsBackupRestoreFailed(), err.Error()) })
		return
	}
	if err := a.repositories.documents.ReplaceAll(ctx, backup.Documents.Vaults, backup.Documents.Links); err != nil {
		a.Post(func() { a.Feedback.Error(locales.SettingsBackupRestoreFailed(), err.Error()) })
		return
	}
	if err := a.repositories.settings.Save(ctx, backup.Settings); err != nil {
		a.Post(func() { a.Feedback.Error(locales.SettingsBackupRestoreFailed(), err.Error()) })
		return
	}
	a.Post(func() {
		a.reloadServices()
		a.bumpBackupSeq()
		a.Feedback.Success(locales.SettingsBackupRestoreDone(), "")
	})
}

// reloadServices 在恢复备份之后重新读取各服务的数据。
func (a *App) reloadServices() {
	a.Settings.Reload()
	a.Studylog.Reload()
	a.Journal.Reload()
	a.Todo.Reload()
	a.Documents.Reload()
}

// writeBackup 以 prefix+时间戳 为名写一份备份；同一秒同名时追加序号。
//
// 参数 dir 是备份目录，prefix 是文件名前缀。
func (a *App) writeBackup(dir, prefix string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	stamp := time.Now().Format("20060102-150405")
	path := filepath.Join(dir, prefix+stamp+".json")
	for index := 2; fileExists(path); index++ {
		path = filepath.Join(dir, fmt.Sprintf("%s%s-%d.json", prefix, stamp, index))
	}
	data, err := a.collectBackup()
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}

// backupDue 报告 dir 里有没有今天的自动备份。
func backupDue(dir string, moment time.Time) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return true
	}
	prefix := "flowlog-auto-" + moment.Format("20060102")
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), prefix) {
			return false
		}
	}
	return true
}

// backupFile 描述磁盘上的一份备份文件。
type backupFile struct {
	// Path 是完整路径。
	Path string
	// Name 是文件名。
	Name string
	// Size 是文件大小（字节）。
	Size int64
	// ModTime 是修改时间。
	ModTime time.Time
}

// listBackupFiles 列出备份目录里的备份文件（自动备份与恢复前备份）。
func listBackupFiles(dir string) []backupFile {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]backupFile, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		if !strings.HasPrefix(name, "flowlog-auto-") && !strings.HasPrefix(name, "flowlog-before-restore-") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		out = append(out, backupFile{
			Path: filepath.Join(dir, name), Name: name, Size: info.Size(), ModTime: info.ModTime(),
		})
	}
	return out
}

// latestBackup 返回目录里最新的一份备份。
func latestBackup(dir string) (backupFile, bool) {
	files := listBackupFiles(dir)
	if len(files) == 0 {
		return backupFile{}, false
	}
	sort.Slice(files, func(left, right int) bool {
		return files[left].ModTime.After(files[right].ModTime)
	})
	return files[0], true
}

// pruneBackups 只保留最新的 keep 份自动备份；恢复前的备份不动。
func pruneBackups(dir string, keep int) error {
	if keep < 1 {
		keep = 1
	}
	files := listBackupFiles(dir)
	auto := make([]backupFile, 0, len(files))
	for _, file := range files {
		if strings.HasPrefix(file.Name, "flowlog-auto-") {
			auto = append(auto, file)
		}
	}
	if len(auto) <= keep {
		return nil
	}
	sort.Slice(auto, func(left, right int) bool {
		return auto[left].ModTime.Before(auto[right].ModTime)
	})
	for _, file := range auto[:len(auto)-keep] {
		if err := os.Remove(file.Path); err != nil {
			return err
		}
	}
	return nil
}

// writeFileAtomic 先写临时文件再改名，避免写到一半留下半个文件。
func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// fileExists 报告路径上是否已经有文件。
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// countDays 统计一组学记覆盖了多少天。
func countDays(entries []studylog.Entry) int {
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		seen[entry.Date] = struct{}{}
	}
	return len(seen)
}
