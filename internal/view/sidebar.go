package view

import (
	"strconv"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sidebar 是左侧导航：品牌、四个页面、月历、外观与版本。
//
// 导航项是自己用 ButtonBase 拼的，为了做出 Material 3 的「药丸指示器」：
// 选中时主色容器底 + 主色文字，悬停时浮现一层 state layer。
func Sidebar(a *app.App) {
	p := design.PaletteOf()
	side := ui.Column().Style(
		s.Width(244), s.NoShrink(true), s.Height(s.Fill),
		s.Background(p.SurfaceContainerLow), s.Gap(4), s.Padding(12),
	)

	side.Children(func() {
		brand()

		ui.Column().Style(s.Gap(2)).Children(func() {
			navItem(a, "/", icon.Home, locales.NavHome, func() int { return 0 })
			navItem(a, "/study", icon.Book, locales.NavStudy, func() int { return a.TodayEntryCount() })
			navItem(a, "/notes", icon.Note, locales.NavJournal, func() int { return a.TodayNoteCount() })
			navItem(a, "/todo", icon.CheckCircle, locales.NavTodo, func() int { return a.OpenTodoCount() })
			navItem(a, "/settings", icon.Settings, locales.NavSettings, func() int { return 0 })
		})

		ui.Spacer()
		MonthCalendar(a)
		sidebarFooter(a)
	})
}

// brand 是侧边栏顶部的标志：应用图标 + 名称。
func brand() {
	p := design.PaletteOf()
	ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Padding(8, 10, 18)).Children(func() {
		if bmp := app.Icon(); bmp != nil {
			ui.Image(bmp).Style(s.Width(32), s.Height(32), s.NoShrink(true))
		} else {
			ui.Box().Style(s.Width(32), s.Height(32), s.Radius(5), s.Background(p.Primary), s.NoShrink(true))
		}
		ui.Column().Style(s.Gap(1)).Children(func() {
			ui.Text(locales.AppName()).Style(s.FontSize(17), s.FontWeight(600), s.TextColor(p.OnSurface), s.SingleLine(true))
			ui.Text("FLOWLOG").Style(s.FontSize(design.FontTiny), s.FontWeight(500),
				s.LetterSpacing(1.6), s.TextColor(p.OnSurfaceVariant), s.SingleLine(true))
		})
	})
}

// navItem 是一个导航项。
//
// 参数 path 是路由路径，icon 是图标，label 是文字，badge 给出右侧的数量
// （为 0 时不显示）。
func navItem(a *app.App, path string, icon *ui.SVG, label func() string, badge func() int) {
	p := design.PaletteOf()
	active := func() bool { return a.Router.Path() == path }
	fg := func() s.Color {
		if active() {
			return p.OnPrimaryContainer
		}
		return p.OnSurfaceVariant
	}

	item := ui.ButtonBase().Key("nav-"+path).Label(label).Style(
		s.Height(44), s.Padding(0, 14), s.Radius(design.RadiusFull), s.Gap(12), s.NoShrink(true),
		design.HoverLayer(p.OnSurface),
		s.Dynamic(func() s.Attr {
			if active() {
				return s.Background(p.PrimaryContainer)
			}
			return s.Attr{}
		}),
	)

	item.Children(func() {
		ui.Icon(icon).Style(s.FontSize(design.FontHeading), s.TextColor(fg))
		ui.Text(label).Style(s.FontSize(design.FontBody), s.FontWeight(s.Bold),
			s.TextColor(fg), s.Grow(1), s.SingleLine(true))
		ui.Show(func() bool { return badge() > 0 }, func() {
			components.Chip(func() string { return strconv.Itoa(badge()) }, components.ToneSecondary)
		})
	})
	item.OnClick(func() { a.Router.Push(path) })
}

// sidebarFooter 是侧边栏底部：外观切换与版本号。
func sidebarFooter(a *app.App) {
	p := design.PaletteOf()
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Padding(6, 2, 2)).Children(func() {
		ui.Dynamic(func() {
			// 按钮说的是「切过去会变成什么」：深色时显示浅色的太阳。
			icon_now, label, tip := icon.Sun, locales.SettingsThemeLight(), locales.SettingsSwitchToLight()
			if !a.Dark.Get() {
				icon_now, label, tip = icon.Moon, locales.SettingsThemeDark(), locales.SettingsSwitchToDark()
			}
			components.IconButton("theme-toggle", tip, icon_now, a.ToggleTheme)
			ui.Text(label).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant), s.SingleLine(true))
		})
		ui.Spacer()
		ui.Text("v"+app.Version).Style(s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant), s.MarginEnd(15))
	})
}
