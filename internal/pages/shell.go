package pages

import (
	"time"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Root 是窗口的内容函数：窗口打开时运行一次，之后由信号驱动。
// 原本在 main 里写 ui.View(view.Root)，现在改成 ui.View(a.Root) 或 ui.View(app.Root)。
func Root(a *app.App) {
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
	c.SetTheme(design.Theme(design.For(themeDark(a)), c.Preferences()))
	ui.Watch(darkNow, func(dark bool, _ bool) {
		a.Dark.Set(dark)
		c.SetTheme(design.Theme(design.For(dark), c.Preferences()))
	})

	flushToasts(a)
	shortcuts(a)

	// 标题栏是自绘的：内容整体让出顶部的高度，标题栏再盖在上面。
	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(components.TitleBarHeight, 0, 0, 0))
	root.Children(func() {
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
			Sidebar(a)
			a.Router.View(func(r *ui.Route) {
				switch {
				case r.Match("/"):
					r.Title(locales.AppNameHome())
					Home(a)
				case r.Match("/study"):
					r.Title(locales.AppNameStudy())
					Study(a)
				case r.Match("/notes"):
					r.Title(locales.AppNameJournal())
					Notes(a)
				case r.Match("/todo"):
					r.Title(locales.AppNameTodo())
					Todo(a)
				case r.Match("/settings"):
					r.Title(locales.AppNameSettings())
					Settings(a)
				default:
					ui.Text(locales.NavNotFound())
				}
			})
		})
	})

	// 弹层写在路由外面：切换页面时它们不会跟着消失。
	StudyEditor(a)
	NoteEditor(a)
	ConfirmDialog(a)
	OnboardingDialog(a)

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
func themeDark(a *app.App) bool {
	switch a.Settings.Peek().Theme {
	case settings.ThemeLight:
		return false
	case settings.ThemeDark:
		return true
	}
	return ui.Current().Theme().Dark
}

// flushToasts 把攒下的提示交给窗口。
func flushToasts(a *app.App) {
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

// Sidebar 是左侧导航
func Sidebar(a *app.App) ui.Element {
	p := design.PaletteOf()
	side := ui.Column().Style(
		s.Width(244), s.NoShrink(true), s.Height(s.Fill),
		s.Background(p.SurfaceContainerLow), s.Gap(4), s.Padding(12),
	)

	side.Children(func() {

		ui.Dynamic(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				components.NavItem(components.NavItemProps{
					Icon: icon.Home, Label: locales.NavHome(), Active: a.Router.Path() == "/",
					OnClick: func() { a.Router.Push("/") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.Book, Label: locales.NavStudy(), Badge: a.TodayEntryCount(), Active: a.Router.Path() == "/study",
					OnClick: func() { a.Router.Push("/study") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.Note, Label: locales.NavJournal(), Badge: a.TodayNoteCount(), Active: a.Router.Path() == "/notes",
					OnClick: func() { a.Router.Push("/notes") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.CheckCircle, Label: locales.NavTodo(), Badge: a.OpenTodoCount(), Active: a.Router.Path() == "/todo",
					OnClick: func() { a.Router.Push("/todo") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.Settings, Label: locales.NavSettings(), Active: a.Router.Path() == "/settings",
					OnClick: func() { a.Router.Push("/settings") },
				})

			})

		})

		ui.Spacer()

		ui.Dynamic(func() {
			components.MonthCalendar(
				a.CalMonth, a.Today.Get(),
				func(date string) bool { return a.HasEntries(date) },
				func(date string) { a.RevealDate.Set(date); a.Router.Push("/study") },
			)
		})

		ui.Dynamic(func() { components.SidebarFooter(a.Dark.Get(), a.ToggleTheme) })

	})
	return side
}

// ConfirmDialog 是全局的确认框：删除记录、恢复备份都用它。
func ConfirmDialog(a *app.App) {
	p := design.PaletteOf()
	components.Dialog(a.Confirm.Open, func() {
		ui.Text(a.Confirm.Title).Style(s.FontSize(design.FontHeading), s.FontWeight(600), s.TextColor(p.OnSurface))
		ui.Text(a.Confirm.Message).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.55))
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(4, 0, 0)).Children(func() {
			ui.Spacer()
			components.TextButton("confirm-cancel", locales.CommonCancel(), func() {
				a.Confirm.Open.Set(false)
			})
			components.FilledButton("confirm-yes", a.Confirm.Yes, nil, func() {
				a.Confirm.Open.Set(false)
				if f := a.Confirm.YesFunc; f != nil {
					f()
				}
			})
		})
	})
}

// OnboardingDialog 是首次启动时询问称呼的弹窗。
func OnboardingDialog(a *app.App) {
	ui.Watch(func() bool { return a.Onboarding.Open.Get() }, func(open bool, _ bool) {
		if open {
			return
		}
		st := a.Settings.Peek()
		if !st.Onboarded {
			st.Onboarded = true
			a.Settings.Set(st)
			a.SaveSettings()
		}
	})

	ui.Show(func() bool { return a.Onboarding.Open.Get() }, func() {
		p := design.PaletteOf()
		ob := &a.Onboarding

		components.Dialog(ob.Open, func() {
			ui.Column().Style(s.Width(420), s.Gap(16)).Children(func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Text(locales.HomeLetGetAcquainted()).Style(
						s.FontSize(design.FontHero), s.FontWeight(600), s.TextColor(p.OnSurface))
					ui.Text(locales.HomeDisplayNameHint()).Style(
						s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.6))
				})

				ui.Field(locales.FieldDisplayName(), func() {
					in := ui.TextInput(ob.Name).
						MaxLength(24).
						Placeholder(locales.HomeNameExample())
					in.OnSubmit(a.FinishOnboarding)
					el := in.Label(locales.FieldDisplayName()).Key("onboarding-name").AutoFocus()
					ui.Watch(func() string { return ob.Err.Get() }, func(v, _ string) {
						if v != "" && el.Valid() {
							el.Focus()
						}
					})
				})

				ui.Show(func() bool { return ob.Err.Get() != "" }, func() {
					ui.Text(func() string { return ob.Err.Get() }).Style(
						s.FontSize(design.FontSmall), s.TextColor(p.Error))
				})

				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					components.TextButton("onboarding-skip", locales.CommonSkip(), a.SkipOnboarding)
					ui.Spacer()
					components.FilledButton("onboarding-start", locales.HomeGetStarted(), nil, a.FinishOnboarding)
				})
			})
		})
	})
}
