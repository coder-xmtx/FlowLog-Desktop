package components

import (
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SidebarFooter 是侧边栏底部：外观切换与版本号
func SidebarFooter(isDark bool, onToggleTheme func()) ui.Element {
	p := design.PaletteOf()
	return ui.Row().Style(
		s.Gap(6),
		s.Align(s.Center),
		s.Padding(6, 2, 2),
	).Children(func() {
		iconNow, label, tip := icon.Sun, locales.SettingsThemeLight(), locales.SettingsSwitchToLight()
		if !isDark {
			iconNow, label, tip = icon.Moon, locales.SettingsThemeDark(), locales.SettingsSwitchToDark()
		}
		IconButton("theme-toggle", tip, iconNow, onToggleTheme)
		ui.Text(label).Style(
			s.FontSize(design.FontCaption),
			s.TextColor(p.OnSurfaceVariant),
			s.SingleLine(true),
		)

		ui.Spacer()
		ui.Text("v"+mygo.App.Version()).Style(
			s.FontSize(design.FontTiny),
			s.TextColor(p.OnSurfaceVariant),
			s.MarginEnd(15),
		)
	})
}
