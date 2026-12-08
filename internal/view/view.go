// Package view 是流记的窗口外壳：根视图、侧边栏、月历与全局弹层。
//
// 页面在 internal/pages，状态与动作在 internal/app，样式在 internal/design。
// 这里只负责把它们拼成一个窗口，并处理窗口级的快捷键与主题。
package view

import (
	"time"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/pages"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Root 是窗口的内容函数：窗口打开时运行一次，之后由信号驱动。
//
// main 里用 ui.View(view.Root) 注册。
func Root(a *app.App) {
	c := ui.Current()

	// 深色与否跟着设置走；「跟随系统」时读窗口偏好。
	// c 是在视图里取的，绑定里再用它读主题是安全的。
	darkNow := func() bool {
		switch a.Settings.Get().Theme {
		case settings.ThemeLight:
			return false
		case settings.ThemeDark:
			return true
		}
		return c.Theme().Dark
	}
	c.SetTheme(design.Theme(design.For(themeDark(a)), c.Preferences()))
	ui.Watch(darkNow, func(dark bool, _ bool) {
		a.Dark.Set(dark)
		c.SetTheme(design.Theme(design.For(dark), c.Preferences()))
	})

	flushToasts(a)
	shortcuts(a)

	// 标题栏是自绘的：内容整体让出顶部的高度，标题栏再盖在上面。
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(titleBarHeight, 0, 0, 0))
	root.Children(func() {
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			Sidebar(a)
			a.Router.View(func(r *ui.Route) {
				switch {
				case r.Match("/"):
					r.Title(locales.AppNameHome())
					pages.Home(a)
				case r.Match("/study"):
					r.Title(locales.AppNameStudy())
					pages.Study(a)
				case r.Match("/notes"):
					r.Title(locales.AppNameJournal())
					pages.Notes(a)
				case r.Match("/todo"):
					r.Title(locales.AppNameTodo())
					pages.Todo(a)
				case r.Match("/settings"):
					r.Title(locales.AppNameSettings())
					pages.Settings(a)
				default:
					ui.Text(locales.NavNotFound())
				}
			})
		})
	})

	// 弹层写在路由外面：切换页面时它们不会跟着消失。
	pages.StudyEditor(a)
	pages.NoteEditor(a)
	ConfirmDialog(a)
	OnboardingDialog(a)

	// 标题栏画在弹层之上：否则写学记 / 随笔时遮罩会挡住拖动与窗口按钮。
	ui.Overlay(func() {
		titleBar(a).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0))
	})
}

// themeDark 报告视图创建时该用深色还是浅色。
func themeDark(a *app.App) bool {
	switch a.Settings.Peek().Theme {
	case settings.ThemeLight:
		return false
	case settings.ThemeDark:
		return true
	}
	return ui.Current().Theme().Dark
}

// flushToasts 把攒下的提示交给窗口：先展示调用之前攒的，之后跟着 ToastSeq 走。
func flushToasts(a *app.App) {
	c := ui.Current()
	drain := func() {
		for _, t := range a.TakeToasts() {
			c.AddToast(ui.Toast{
				ID:          t.Title, // 同一个标题的提示就地更新，而不是叠一摞
				Title:       t.Title,
				Description: t.Desc,
				Type:        t.Type,
				Action:      t.Action,
				OnAction:    t.OnAct,
				Timeout:     4 * time.Second,
			})
		}
	}
	drain()
	ui.Watch(func() int { return a.ToastSeq.Get() }, func(_, _ int) { drain() })
}

// shortcuts 处理窗口级快捷键。
func shortcuts(a *app.App) {
	ui.Shortcut(ui.Cmd, ui.KeyN, func() { a.OpenEditor(a.Today.Peek(), "") })
	ui.Shortcut(ui.Cmd, ui.Key1, func() { a.Router.Push("/") })
	ui.Shortcut(ui.Cmd, ui.Key2, func() { a.Router.Push("/study") })
	ui.Shortcut(ui.Cmd, ui.Key3, func() { a.Router.Push("/todo") })
	ui.Shortcut(ui.Cmd, ui.Key4, func() { a.Router.Push("/settings") })
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		a.Router.Push("/study")
		a.FocusSearch.Set(true)
	})
}
