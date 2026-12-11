// Package workspace 是界面组装层：把各 feature 的页面装进窗口外壳。
//
// 它负责模式切换（记录 / 文稿 / 设置）、自绘标题栏、记录模式的侧边栏与概览页，
// 以及全局弹层（确认框、首次启动引导、提示）。它只调用 feature 的公开接口，
// 不知道数据库与文件系统细节；这些由 app 层通过 Deps 注入。
package workspace

import (
	"flowlog-desktop/internal/features/documents"
	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/features/studylog"
	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/features/wallpaper"
	"flowlog-desktop/internal/shared/clock"
	"flowlog-desktop/internal/shared/feedback"

	"github.com/egoist/mygo/ui"
)

// Mode 是窗口的顶层模式，对应标题栏上的三个页签。
type Mode int

const (
	// ModeRecords 是记录模式：学记、随笔与待办。
	ModeRecords Mode = iota
	// ModeDocuments 是文稿模式：Markdown 的阅读与写作。
	ModeDocuments
	// ModeSettings 是设置模式。
	ModeSettings
)

// RecordsPage 是记录模式里的二级页面。
type RecordsPage int

const (
	// RecordsOverview 是记录模式的概览页（点“记录模式”页签回到这里）。
	RecordsOverview RecordsPage = iota
	// RecordsStudy 是学记页。
	RecordsStudy
	// RecordsJournal 是随笔页。
	RecordsJournal
	// RecordsTodo 是待办页。
	RecordsTodo
)

// Deps 是外壳需要的全部依赖与窗口动作，由 app 层注入。
//
// 不直接把 app.App 传进来，是为了让 workspace 与 app 的依赖方向保持单向：
// workspace 不认识 app，app 负责组装。
type Deps struct {
	// Clock 是“今天 / 现在”的信号。
	Clock *clock.Clock
	// Feedback 是全局提示与确认框中心。
	Feedback *feedback.Center
	// Settings 是设置服务。
	Settings *settings.Service
	// Studylog 是学记服务。
	Studylog *studylog.Service
	// Journal 是随笔服务。
	Journal *journal.Service
	// Todo 是待办服务。
	Todo *todo.Service
	// Documents 是文稿服务。
	Documents *documents.Service
	// Wallpaper 是每日一图服务。
	Wallpaper *wallpaper.Service
	// SettingsEnv 是设置页需要的应用环境（路径、备份、更新）。
	SettingsEnv settings.Env

	// Maximized 报告窗口是否最大化，标题栏按钮跟着它换图标。
	Maximized *ui.Signal[bool]
	// MinimizeWindow 最小化窗口。
	MinimizeWindow func()
	// ToggleMaximizeWindow 在最大化与还原之间切换。
	ToggleMaximizeWindow func()
	// CloseWindow 关闭窗口。
	CloseWindow func()
}
