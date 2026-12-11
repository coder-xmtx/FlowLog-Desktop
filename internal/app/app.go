// Package app 是流记的组装层：打开数据、构造各 feature 的服务、开窗口，
// 并把应用级的能力（路径、备份、更新、窗口动作）注入给界面。
//
// 它不画界面：界面在 internal/workspace 与各 feature 的 page.go 里。
// 依赖方向是单向的：app → workspace → features → shared。
package app

import (
	"path/filepath"
	"strings"

	"flowlog-desktop/internal/features/documents"
	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/features/studylog"
	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/features/wallpaper"
	"flowlog-desktop/internal/shared/clock"
	"flowlog-desktop/internal/shared/database"
	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/workspace"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// App 是应用的全部状态与服务。
//
// 数据都在各 feature 的 service 里，这里只保留应用级的东西：数据库句柄、
// 窗口、更新状态、备份提示与跨 feature 的组装信息。
type App struct {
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

	// DB 是数据库句柄。
	DB *database.DB
	// Window 是主窗口，供文件对话框、窗口动作与后台任务回到主线程使用。
	Window *mygo.Window

	// Maximized 报告窗口是否最大化，标题栏的按钮跟着它换图标。
	Maximized *ui.Signal[bool]
	// releaseNotes 是当前版本的发布说明。
	releaseNotes *ui.Signal[string]
	// backupSeq 每做一次备份加一，设置页据此重算备份状态。
	backupSeq *ui.Signal[int]

	// update 是自动更新的状态。
	update UpdateState
	// version 是当前应用版本号（来自 mygo.json）。
	version string

	// repositories 留给备份与恢复使用：跨 feature 的整体读写需要直接访问
	// 各 feature 的仓储接口；界面不会用到它们。
	repositories repositories
}

// repositories 是各 feature 的仓储，只有 app 层持有。
type repositories struct {
	studylog  studylog.Repository
	journal   journal.Repository
	todo      todo.Repository
	settings  settings.Repository
	documents documents.Repository
}

// New 打开数据、构造各 feature 的服务，返回应用状态。
//
// 参数 version 是 mygo.json 里的版本号，changelog 是仓库根目录的 CHANGELOG.md 内容。
// 窗口会在这之后由 main 创建；界面通过 Deps 拿到已经就绪的服务。
func New(version, changelog string) (*App, error) {
	app := &App{
		Clock:        clock.New(),
		Feedback:     feedback.New(),
		Maximized:    ui.NewSignal(false),
		releaseNotes: ui.NewSignal(""),
		backupSeq:    ui.NewSignal(0),
		version:      version,
		update:       newUpdateState(),
	}

	// 路径：数据库、文稿与缓存都放在应用根目录下，目录先建好。
	root, err := platform.Root()
	if err != nil {
		return nil, err
	}
	dataDir, err := platform.DataDir()
	if err != nil {
		return nil, err
	}
	if _, err := platform.EnsureDir(dataDir); err != nil {
		return nil, err
	}
	if _, err := platform.EnsureDir(filepath.Join(root, "document")); err != nil {
		return nil, err
	}
	if _, err := platform.EnsureDir(filepath.Join(root, "cache")); err != nil {
		return nil, err
	}
	// 让 MyGo 的窗口状态等文件也落在应用根目录，而不是随可执行文件名变化。
	mygo.App.SetPath(mygo.PathUserData, root)

	db, quarantined, err := database.Open(
		filepath.Join(dataDir, database.FileName),
		[]database.Migrator{
			settings.Migrator(),
			studylog.Migrator(),
			journal.Migrator(),
			todo.Migrator(),
			documents.Migrator(),
		},
	)
	if err != nil {
		return nil, err
	}
	app.DB = db

	// 仓储与服务：服务构造时会同步读一次数据库，所以这里失败就退出。
	app.repositories = repositories{
		studylog:  studylog.NewSQLiteRepository(db.DB),
		journal:   journal.NewSQLiteRepository(db.DB),
		todo:      todo.NewSQLiteRepository(db.DB),
		settings:  settings.NewSQLiteRepository(db.DB),
		documents: documents.NewSQLiteRepository(db.DB),
	}

	settingsService, err := settings.New(app.repositories.settings, app.Feedback)
	if err != nil {
		return nil, err
	}
	app.Settings = settingsService

	studyService, err := studylog.New(app.repositories.studylog, app.Clock, app.Feedback)
	if err != nil {
		return nil, err
	}
	app.Studylog = studyService

	journalService, err := journal.New(app.repositories.journal, app.Clock, app.Feedback)
	if err != nil {
		return nil, err
	}
	app.Journal = journalService

	todoService, err := todo.New(app.repositories.todo, app.Clock, app.Feedback)
	if err != nil {
		return nil, err
	}
	app.Todo = todoService

	documentsService, err := documents.New(app.repositories.documents, app.Feedback, app.Post)
	if err != nil {
		return nil, err
	}
	app.Documents = documentsService

	wallpaperCache, err := wallpaper.NewCache()
	if err != nil {
		return nil, err
	}
	app.Wallpaper = wallpaper.New(wallpaperCache, wallpaper.NewFetcher(), app.Feedback, app.Post)

	app.releaseNotes.Set(ExtractReleaseNotes(changelog, version))

	// 界面语言必须在窗口创建之前生效：页面里的文案在创建时取当前语言。
	mygo.App.SetLocale(string(settingsService.Settings().Peek().Language))

	if quarantined != "" {
		app.Feedback.Error(locales.StartupLegacyDatabase(), quarantined)
	}
	return app, nil
}

// Start 做那些要等窗口就绪之后才能开始的事：时钟、背景图、备份与更新检查。
func (a *App) Start() {
	if a.Window != nil {
		platform.SetDialogParent(a.Window)
	}
	a.Clock.Start(a.Post)
	a.Wallpaper.Start(a.Post)
	a.Documents.RefreshTrees()
	a.autoBackup()
	a.checkForUpdatesLater()
}

// SetWindow 记住主窗口，并接上最大化状态。
//
// 参数 window 是主窗口。
func (a *App) SetWindow(window *mygo.Window) {
	a.Window = window
	if window == nil {
		return
	}
	a.Maximized.Set(window.IsMaximized())
	window.OnMaximize(func() { a.Maximized.Set(true) })
	window.OnUnmaximize(func() { a.Maximized.Set(false) })
}

// Deps 返回界面外壳需要的依赖。
func (a *App) Deps() workspace.Deps {
	return workspace.Deps{
		Clock:                a.Clock,
		Feedback:             a.Feedback,
		Settings:             a.Settings,
		Studylog:             a.Studylog,
		Journal:              a.Journal,
		Todo:                 a.Todo,
		Documents:            a.Documents,
		Wallpaper:            a.Wallpaper,
		SettingsEnv:          a,
		Maximized:            a.Maximized,
		MinimizeWindow:       a.minimizeWindow,
		ToggleMaximizeWindow: a.toggleMaximizeWindow,
		CloseWindow:          a.closeWindow,
	}
}

// Post 把 fn 放到主线程执行；没有窗口时直接执行。
//
// 后台 goroutine 改界面状态（包括弹提示）一律经过它。
func (a *App) Post(fn func()) {
	if a.Window != nil {
		a.Window.Update(fn)
		return
	}
	fn()
}

// minimizeWindow 最小化主窗口。
func (a *App) minimizeWindow() {
	if a.Window != nil {
		a.Window.Minimize()
	}
}

// toggleMaximizeWindow 在最大化与还原之间切换。
func (a *App) toggleMaximizeWindow() {
	if a.Window != nil {
		a.Window.ToggleMaximize()
	}
}

// closeWindow 关闭主窗口。
func (a *App) closeWindow() {
	if a.Window != nil {
		a.Window.Close()
	}
}

// Close 关闭数据库；应用退出时调用。
func (a *App) Close() {
	if a.DB != nil {
		_ = a.DB.Close()
	}
}

// AppVersion 返回当前应用版本号（不带 v 前缀）。
func (a *App) AppVersion() string {
	if a.version != "" {
		return a.version
	}
	return mygo.App.Version()
}

// ReleaseNotes 返回当前版本的发布说明信号，设置页的“关于”会展示它。
func (a *App) ReleaseNotes() *ui.Signal[string] { return a.releaseNotes }

// DataDir 返回数据库与备份所在的目录。
func (a *App) DataDir() string {
	dir, err := platform.DataDir()
	if err != nil {
		return ""
	}
	return dir
}

// DocumentsDir 返回默认文稿目录。
func (a *App) DocumentsDir() string {
	dir, err := platform.DocumentsDir()
	if err != nil {
		return ""
	}
	return dir
}

// CacheDir 返回缓存根目录。
func (a *App) CacheDir() string {
	dir, err := platform.CacheDir()
	if err != nil {
		return ""
	}
	return dir
}

// WallpaperCacheDir 返回每日一图缓存目录。
func (a *App) WallpaperCacheDir() string {
	dir, err := platform.CacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "wallpaper")
}

// BackupsDir 返回自动备份目录。
func (a *App) BackupsDir() string {
	dir, err := platform.BackupsDir()
	if err != nil {
		return ""
	}
	return dir
}

// OpenPath 用系统文件管理器打开目录。
//
// 参数 path 是要打开的目录或文件。
func (a *App) OpenPath(path string) {
	if path == "" {
		return
	}
	if err := platform.OpenPath(path); err != nil {
		a.Feedback.Error(locales.CommonErrorOpenLocation(), err.Error())
	}
}

// DataSummary 返回记录天数、记录条数与待办条数，供设置页展示。
func (a *App) DataSummary() (days, entries, todos int) {
	stats := a.Studylog.Stats()
	_, total := a.Todo.Progress()
	return stats.Days, stats.Entries, total
}

// DatabaseSize 返回数据库文件大小（字节）。
func (a *App) DatabaseSize() int64 {
	if a.DB == nil {
		return 0
	}
	return a.DB.Size()
}

// ExtractReleaseNotes 从 CHANGELOG 里取出某个版本的说明。
//
// 参数 changelog 是整份 CHANGELOG.md，version 形如 "0.7.0"；
// 找不到这一节时返回空字符串。
func ExtractReleaseNotes(changelog, version string) string {
	lines := strings.Split(changelog, "\n")
	start := -1
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") && strings.TrimSpace(strings.TrimPrefix(trimmed, "## ")) == version {
			start = index + 1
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
