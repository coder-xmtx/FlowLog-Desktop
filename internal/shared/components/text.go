package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconText 返回一行“图标 + 文字”，并处理两者的视觉对齐。
//
// 参数 svg 是行内图标，label 是文字，size 是文字字号，color 是图标与文字
// 共用的颜色。
//
// 对齐的原理：Row 的 s.Align(s.Center) 对齐的是每个孩子的行盒，而文字的
// 墨迹并不在行盒正中——中文字形的视觉中心比行盒中心低约 0.07em；图标的
// 墨迹在它自己的盒子里是居中的。所以只设置居中时，图标看起来会偏高一点点。
// 这里把图标按字号的比例下移 0.07em，让两者的视觉中心重合。
func IconText(svg *ui.SVG, label string, size float32, color s.Color) ui.Element {
	return ui.Row().Style(
		s.Gap(6), s.Align(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Icon(svg).Style(
			s.Width(size*design.IconTextSizeRatio),
			s.Height(size*design.IconTextSizeRatio),
			s.TextColor(color),
			s.Y(design.IconOpticalShift(size)),
		)
		ui.Text(label).Style(
			s.FontSize(size), s.LineHeight(1.2),
			s.TextColor(color), s.SingleLine(true),
		)
	})
}

// IconTextDynamic 是 IconText 的可变版本：文字、字号、颜色都可以跟着信号变化。
//
// 参数 svg 是图标，label 返回当前文字，size 返回当前字号，color 返回当前颜色。
// 用在需要显示计数、或者跟随界面语言变化的地方。
func IconTextDynamic(
	svg *ui.SVG,
	label func() string,
	size func() float32,
	color func() s.Color,
) ui.Element {
	return ui.Row().Style(
		s.Gap(6), s.Align(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Icon(svg).Style(
			s.Width(func() s.Length { return s.Px(size() * design.IconTextSizeRatio) }),
			s.Height(func() s.Length { return s.Px(size() * design.IconTextSizeRatio) }),
			s.TextColor(color),
			s.Y(func() float32 { return design.IconOpticalShift(size()) }),
		)
		ui.Text(label).Style(
			s.FontSize(func() float32 { return size() }),
			s.LineHeight(1.2),
			s.TextColor(color),
			s.SingleLine(true),
		)
	})
}

// SectionTitle 是区块小标题：比正文大一点、字重 600。
//
// 参数 label 是标题文字。
func SectionTitle(label string) ui.Element {
	palette := design.PaletteOf()
	return ui.Text(label).Style(
		s.FontSize(design.FontLead), s.FontWeight(600),
		s.TextColor(palette.OnSurface), s.SingleLine(true),
	)
}
