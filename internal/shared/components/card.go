package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card 是一张 Material 3 的悬浮卡片。
//
// 浅色下是白底 + 极淡投影，深色下是略高于背景的容器色，两者都不描边，
// 靠层次而不是边框区分，观感更轻。参数 body 在卡片内构建内容。
func Card(body func()) ui.Element {
	lightShadow := s.Shadow(
		s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(23, 32, 74, 0.04)},
		s.BoxShadow{Y: 6, Blur: 16, Color: s.RGBA(23, 32, 74, 0.05)},
	)
	st := s.Of(
		s.Padding(20), s.Gap(14), s.Radius(design.RadiusMD),
		s.Background(s.LightDark(design.Light().SurfaceContainerLowest, design.Dark().SurfaceContainer)),
		lightShadow,
	)
	return ui.Column().Style(st).Children(body)
}

// SectionCard 是带小标题的卡片，设置页与首页的区块都用它。
//
// 参数 title 是区块标题，hint 是标题右侧的浅色补充（可为空），body 构建内容。
func SectionCard(title, hint string, body func()) ui.Element {
	p := design.PaletteOf()
	return Card(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.FontSize(design.FontLead), s.FontWeight(600), s.TextColor(p.OnSurface))
			if hint != "" {
				ui.Text(hint).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
			}
		})
		body()
	})
}
