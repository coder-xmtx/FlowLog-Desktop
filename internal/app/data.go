package app

import (
	"strings"
	"time"

	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/store"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// 数据的导入导出与恢复：都在后台跑，结果通过 Post 回到主线程。

// Reload 重新从数据库读取全部数据（恢复备份之后）。
func (a *App) Reload() {
	days, err := a.Store.Days()
	if err != nil {
		a.ToastError(locales.StudyReadFailed(), err.Error())
		return
	}
	a.Days = days
	a.EnsureToday()

	todos, err := a.Store.Todos()
	if err != nil {
		a.ToastError(locales.TodoReadFailed(), err.Error())
		return
	}
	a.Todos = todos

	notes, err := a.Store.Notes()
	if err != nil {
		a.ToastError(locales.JournalReadFailed(), err.Error())
		return
	}
	a.Notes = notes

	// 设置也可能被备份覆盖（外观、称呼、自动备份）。
	if st, err := a.Store.Settings(); err == nil {
		a.Settings = st
	}

	// 列表状态复位：数据换了一批，旧的滚动位置与选中项已无意义。
	a.StudyList = ui.ListState{}
	a.TodoList = ui.ListState{}
	a.NoteList = ui.ListState{}
	a.Filtered = nil
	a.Visible = nil
}

// ExportBackup 选择位置并导出一份 JSON 备份。
//
// 文件对话框会阻塞，所以整段跑在 goroutine 里。
func (a *App) ExportBackup() {
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      a.Win,
			Title:       locales.BackupExport(),
			ButtonLabel: locales.CommonExport(),
			DefaultPath: "flowlog-backup-" + model.Today() + ".json",
			Filters:     []mygo.FileFilter{{Name: locales.BackupJson(), Extensions: []string{"json"}}},
		})
		if err != nil {
			a.Post(func() { a.ToastError(locales.DialogOpenSaveFailed(), err.Error()) })
			return
		}
		if path == "" {
			return // 用户取消
		}
		if err := a.Store.ExportFile(path); err != nil {
			a.Post(func() { a.ToastError(locales.BackupExportFailed(), err.Error()) })
			return
		}
		a.Post(func() { a.Toast(locales.BackupExported(), path) })
	}()
}

// ChooseBackup 选择一份备份，确认后替换全部数据。
func (a *App) ChooseBackup() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.Win,
			Title:   locales.BackupChooseFile(),
			Filters: []mygo.FileFilter{{Name: locales.BackupJson(), Extensions: []string{"json"}}},
		})
		if err != nil {
			a.Post(func() { a.ToastError(locales.DialogOpenFileFailed(), err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		b, err := store.ReadBackup(paths[0])
		if err != nil {
			a.Post(func() {
				a.ToastError(locales.BackupNotFlowlog(), locales.BackupChooseFromExport())
			})
			return
		}
		a.Post(func() {
			a.Confirm = ConfirmState{
				Open:    true,
				Title:   locales.BackupRestoreConfirm(),
				Message: locales.BackupContains(len(b.Days), len(b.Todos)),
				Yes:     locales.CommonRestore(),
				YesFunc: func() { go a.restoreBackup(b) },
			}
		})
	}()
}

// restoreBackup 在后台写库，完成后刷新界面。
//
// 覆盖之前先自动存一份「恢复前」的备份：恢复本身不可撤销，
// 万一选错了文件，还能从备份目录里找回原来的数据。
func (a *App) restoreBackup(b *store.Backup) {
	if _, err := a.Store.BackupBeforeRestore(a.BackupDir(), time.Now()); err != nil {
		a.Post(func() { a.ToastError(locales.BackupBeforeRestoreFailed(), err.Error()) })
		return
	}
	if err := a.Store.Restore(b); err != nil {
		a.Post(func() { a.ToastError(locales.BackupRestoreFailed(), err.Error()) })
		return
	}
	a.Post(func() {
		a.Reload()
		a.Toast(locales.BackupRestoreComplete(), locales.StudyDaysWithTodos(len(b.Days), len(b.Todos)))
	})
}

// ExtractReleaseNotes 从 CHANGELOG 里取出某个版本的说明。
//
// 参数 changelog 是整份 CHANGELOG.md，version 形如 "0.5.1"；
// 找不到这一节时返回空字符串。
func ExtractReleaseNotes(changelog, version string) string {
	lines := strings.Split(changelog, "\n")
	start := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") && strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")) == version {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return ""
	}
	var out []string
	for _, line := range lines[start:] {
		if strings.HasPrefix(strings.TrimSpace(line), "## ") {
			break
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
