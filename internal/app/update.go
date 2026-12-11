package app

import (
	"context"
	"errors"
	"time"

	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// UpdateState 是自动更新的进度与结果。
type UpdateState struct {
	// Checking 表示正在检查。
	Checking *ui.Signal[bool]
	// Installing 表示正在下载安装。
	Installing *ui.Signal[bool]
	// Progress 是安装进度 0–1。
	Progress *ui.Signal[float64]
	// Err 是上一次检查或安装的错误。
	Err *ui.Signal[string]
	// Version 是新版本号；空表示已是最新。
	Version *ui.Signal[string]
	// Notes 是新版本的更新说明。
	Notes *ui.Signal[string]
	// available 是待安装的更新，只在主线程读写。
	available *mygo.Update
}

// newUpdateState 创建更新状态的全部信号。
func newUpdateState() UpdateState {
	return UpdateState{
		Checking:   ui.NewSignal(false),
		Installing: ui.NewSignal(false),
		Progress:   ui.NewSignal(0.0),
		Err:        ui.NewSignal(""),
		Version:    ui.NewSignal(""),
		Notes:      ui.NewSignal(""),
	}
}

// UpdateSupported 报告这个构建能不能自更新。
func UpdateSupported() bool { return mygo.Updater.Enabled() }

// UpdateSupported 报告这个构建能不能自更新（设置页 Env 用）。
func (a *App) UpdateSupported() bool { return UpdateSupported() }

// UpdateChecking 报告是否正在检查更新。
func (a *App) UpdateChecking() *ui.Signal[bool] { return a.update.Checking }

// UpdateInstalling 报告是否正在下载安装更新。
func (a *App) UpdateInstalling() *ui.Signal[bool] { return a.update.Installing }

// UpdateProgress 是安装进度，0–1。
func (a *App) UpdateProgress() *ui.Signal[float64] { return a.update.Progress }

// UpdateError 是最近一次检查或安装的错误。
func (a *App) UpdateError() *ui.Signal[string] { return a.update.Err }

// UpdateVersion 是发现的新版本号；空表示没有新版本。
func (a *App) UpdateVersion() *ui.Signal[string] { return a.update.Version }

// UpdateNotes 是新版本的更新说明。
func (a *App) UpdateNotes() *ui.Signal[string] { return a.update.Notes }

// checkForUpdatesLater 在启动后稍等一会儿再静默检查一次。
func (a *App) checkForUpdatesLater() {
	if !UpdateSupported() {
		return
	}
	time.AfterFunc(8*time.Second, func() {
		a.CheckUpdates(false)
	})
}

// CheckUpdates 检查新版本。
//
// 参数 manual 为 true 时把结果也反馈到界面上（发现新版本、已是最新、失败原因）。
func (a *App) CheckUpdates(manual bool) {
	if a.update.Checking.Peek() {
		return
	}
	a.update.Checking.Set(true)
	a.update.Err.Set("")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		update, err := mygo.Updater.Check(ctx)
		apply := func() {
			a.update.Checking.Set(false)
			switch {
			case err != nil && manual:
				a.update.Err.Set(updateErrText(err))
			case update == nil && manual:
				a.Feedback.Success(locales.UpdateLatest(), locales.UpdateCurrentVersion(mygo.App.Version()))
			case update != nil:
				a.update.Version.Set(update.Version)
				a.update.Notes.Set(update.Notes)
				a.update.available = update
				if manual {
					a.Feedback.Success(locales.UpdateNewVersion(), "v"+update.Version)
				}
			}
		}
		a.Post(apply)
	}()
}

// InstallUpdate 下载并安装待安装的更新，完成后重启应用。
func (a *App) InstallUpdate() {
	update := a.update.available
	if update == nil || a.update.Installing.Peek() {
		return
	}
	a.update.Installing.Set(true)
	a.update.Progress.Set(0)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()

		lastPercent := -1
		err := update.Install(ctx, func(downloaded, total int64) {
			if total <= 0 {
				return
			}
			percent := int(float64(downloaded) * 100 / float64(total))
			if percent == lastPercent {
				return
			}
			lastPercent = percent
			a.Post(func() { a.update.Progress.Set(float64(percent) / 100) })
		})

		a.Post(func() {
			a.update.Installing.Set(false)
			if err != nil {
				a.update.Err.Set(err.Error())
				a.Feedback.Error(locales.UpdateFailed(), err.Error())
				return
			}
			// Relaunch 要在主线程上做。
			mygo.App.Relaunch()
		})
	}()
}

// updateErrText 把更新错误翻成一句人能看懂的话。
func updateErrText(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, mygo.ErrUpdatesDisabled):
		return locales.UpdateNotSupportedBuild()
	case errors.Is(err, context.DeadlineExceeded):
		return locales.UpdateGithubTimeout()
	}
	return locales.UpdateCheckFailed(err.Error())
}
