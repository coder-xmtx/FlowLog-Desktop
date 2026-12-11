package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card 是一张 Material 3 的悬浮卡片。
//
// 浅色下是白底加极淡投影，深色下是略高于背景的容器色；两者都不描边，
// 靠层次而不是边框区分。参数 content 在卡片内构建内容。
func Card(content func()) ui.Element {
	return ui.Column().Style(s.Of(
		s.Padding(20), s.Gap(14), s.Radius(design.RadiusMD),
		s.Background(design.CardSurface()),
		design.CardShadow(),
	)).Children(content)
}

// SectionCard 是带小标题的卡片，设置页与概览页的区块都用它。
//
// 参数 title 是区块标题，hint 是标题右侧的浅色补充（可为空），
// body 构建卡片内容。
func SectionCard(title, hint string, body func()) ui.Element {
	palette := design.PaletteOf()
	return Card(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			SectionTitle(title)
			if hint != "" {
				ui.Text(hint).Style(
					s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
					s.SingleLine(true),
				)
			}
		})
		body()
	})
}

// InsetPanel 是卡片里再浅一层的凹陷容器：备注、路径、说明这类内容放进去。
//
// 参数 content 构建容器内容。
func InsetPanel(content func()) ui.Element {
	return ui.Column().Style(
		s.Padding(12, 14), s.Gap(6), s.Radius(design.RadiusSM),
		s.Background(design.InsetSurface()),
	).Children(content)
}

// Divider 是一条 1 DIP 的分隔线，颜色用最弱的描边色。
func Divider() ui.Element {
	return ui.Box().Style(
		s.Height(1),
		s.Background(design.PaletteOf().OutlineVariant),
		s.Margin(2, 0),
	)
}
