package app

import (
	"time"

	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/pages"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Root 是窗口的内容函数：窗口打开时运行一次，之后由信号驱动。
// 原本在 main 里写 ui.View(view.Root)，现在改成 ui.View(a.Root) 或 ui.View(app.Root)。
func (a *App) Root() {
	c := ui.Current()

	darkNow := func() bool {
		switch a.Settings.Get().Theme {
		case settings.ThemeLight:
			return false
		case settings.ThemeDark:
			return true
		}
		return c.Theme().Dark
	}
	c.SetTheme(design.Theme(design.For(a.themeDark()), c.Preferences()))
	ui.Watch(darkNow, func(dark bool, _ bool) {
		a.Dark.Set(dark)
		c.SetTheme(design.Theme(design.For(dark), c.Preferences()))
	})

	a.flushToasts()
	a.shortcuts()

	// 标题栏是自绘的：内容整体让出顶部的高度，标题栏再盖在上面。
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(components.TitleBarHeight, 0, 0, 0))
	root.Children(func() {
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			a.Sidebar()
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
	a.ConfirmDialog()
	a.OnboardingDialog()

	// 标题栏画在弹层之上：否则写学记 / 随笔时遮罩会挡住拖动与窗口按钮。
	ui.Overlay(func() {
		components.TitleBar(
			a.Maximized,
			a.MinimizeWindow,
			a.ToggleMaximizeWindow,
			a.CloseWindow).Style(
			s.Position(s.Absolute),
			s.Left(0), s.Top(0), s.Right(0),
		)
	})
}

// themeDark 报告视图创建时该用深色还是浅色。
func (a *App) themeDark() bool {
	switch a.Settings.Peek().Theme {
	case settings.ThemeLight:
		return false
	case settings.ThemeDark:
		return true
	}
	return ui.Current().Theme().Dark
}

// flushToasts 把攒下的提示交给窗口。
func (a *App) flushToasts() {
	c := ui.Current()
	drain := func() {
		for _, t := range a.TakeToasts() {
			c.AddToast(ui.Toast{
				ID:          t.Title,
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
func (a *App) shortcuts() {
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
