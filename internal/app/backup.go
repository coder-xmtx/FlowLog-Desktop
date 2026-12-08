// 自动备份在应用层的部分：启动时补一份、按钮手动备份、设置页的状态文字。
//
// 文件读写都在 internal/store/autobackup.go：这边只负责挑时机、
// 把耗时操作放到后台 goroutine，再用 Post 回到主线程更新界面。
package app

import (
	"fmt"
	"path/filepath"
	"time"

	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"
	"flowlog-desktop/internal/store"
)

// BackupDir 返回备份目录：与数据库放在一起的 backups/ 子目录。
func (a *App) BackupDir() string {
	return store.AutoBackupDir(a.Store.Path())
}

// AutoBackup 在启动时补一份当天的备份。
//
// 每天只在第一次启动时备份：如果 backups/ 里已经有今天的文件就直接跳过。
// 失败只弹一条错误提示，不打断启动；成功时不打扰用户。
func (a *App) AutoBackup() {
	st := a.Settings.Peek()
	if !st.AutoBackup {
		return
	}
	dir := a.BackupDir()
	now := time.Now()
	if !store.BackupDue(dir, now) {
		return
	}
	if _, err := a.Store.AutoBackup(dir, st.BackupKeep, now); err != nil {
		a.ToastError(locales.BackupAutoFailed(), err.Error())
	}
	a.bumpBackupSeq()
}

// BackupNow 立即备份一次，并把结果告诉用户。
//
// 从按钮触发，写文件放在 goroutine 里，完成后回到主线程弹提示。
func (a *App) BackupNow() {
	st := a.Settings.Peek()
	go func() {
		path, err := a.Store.AutoBackup(a.BackupDir(), st.BackupKeep, time.Now())
		if err != nil {
			a.Post(func() { a.ToastError(locales.BackupFailed(), err.Error()) })
			return
		}
		name := filepath.Base(path)
		a.Post(func() {
			a.bumpBackupSeq()
			a.Toast(locales.CommonBackedUp(), name)
		})
	}()
}

// bumpBackupSeq 通知设置页：备份目录里的内容变了，状态文字该重算。
func (a *App) bumpBackupSeq() {
	a.BackupSeq.Set(a.BackupSeq.Peek() + 1)
}

// BackupStatus 描述最近一份备份，给设置页显示。
//
// 返回两段文字：第一段是「上次备份 …」，第二段是备份目录的绝对路径。
// 它会读磁盘，调用方应当把它放进随 BackupSeq 重算的记忆值里。
func (a *App) BackupStatus() (line, dir string) {
	dir = a.BackupDir()
	info, ok := store.LatestBackup(dir)
	if !ok {
		return locales.BackupNeverDone(), dir
	}
	return locales.BackupLastBackup(info.ModTime.Format(utils.ShortDateTimeLayout()), FormatSize(info.Size)), dir
}

// FormatSize 把字节数写成人类可读的大小。
func FormatSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
