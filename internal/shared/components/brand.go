package components

import (
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Brand 是侧边栏顶部的标志：应用图标 + 名称
func Brand() ui.Element {
	p := design.PaletteOf()
	return ui.Row().Style(
		s.Gap(10),
		s.Align(s.Center), s.Padding(8, 10, 18),
	).Children(func() {
		if bmp := AppIcon(); bmp != nil {
			ui.Image(bmp).Style(s.Width(32), s.Height(32), s.NoShrink(true))
		} else {
			ui.Box().Style(
				s.Width(32), s.Height(32),
				s.Radius(5),
				s.Background(p.Primary),
				s.NoShrink(true),
			)
		}
		ui.Column().Style(s.Gap(1)).Children(func() {
			ui.Text(locales.AppName()).Style(
				s.FontSize(17), s.FontWeight(600),
				s.TextColor(p.OnSurface),
				s.SingleLine(true),
			)
			ui.Text("FLOWLOG").Style(
				s.FontSize(design.FontTiny), s.FontWeight(500),
				s.LetterSpacing(1.6),
				s.TextColor(p.OnSurfaceVariant),
				s.SingleLine(true),
			)
		})
	})
}
