package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone 是芯片的语气：决定底色与文字色。
type Tone int

const (
	// ToneNeutral 是中性芯片：弱底、次要文字。
	ToneNeutral Tone = iota
	// TonePrimary 是主色芯片：用于科目这类需要认出来的标签。
	TonePrimary
	// ToneSecondary 是辅色芯片：用于日期、数量。
	ToneSecondary
	// ToneTertiary 是第三色芯片：用于“已复习”“已完成”这类正向状态。
	ToneTertiary
	// ToneError 是错误芯片：过期、失败。
	ToneError
	// ToneWarning 是提醒芯片：即将到期、重要。
	ToneWarning
)

// Chip 是一枚 Material 3 的标签芯片。
//
// 参数 text 是内容，tone 决定配色；返回的芯片是固定高度的胶囊，
// 不会因为父容器拉伸而变形。
func Chip[V ui.StringValue](text V, tone Tone) ui.Element {
	palette := design.PaletteOf()
	background, foreground := chipColors(palette, tone)
	return ui.Row().Style(
		s.Padding(3, 10), s.Radius(design.RadiusXS), s.Background(background),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(
			s.FontSize(design.FontCaption), s.FontWeight(500),
			s.TextColor(foreground), s.SingleLine(true),
		)
	})
}

// ChipWithIcon 是带小图标的芯片，用于重要级这类需要图标的标签。
//
// 参数 svg 是图标，text 是内容，tone 决定配色。
func ChipWithIcon(svg *ui.SVG, text string, tone Tone) ui.Element {
	palette := design.PaletteOf()
	background, foreground := chipColors(palette, tone)
	return ui.Row().Style(
		s.Padding(3, 8), s.Radius(design.RadiusXS), s.Background(background),
		s.Align(s.Center), s.Gap(4), s.NoShrink(true),
	).Children(func() {
		ui.Icon(svg).Style(
			s.Width(design.FontTiny), s.Height(design.FontTiny),
			s.TextColor(foreground), s.Y(design.IconOpticalShift(design.FontCaption)),
		)
		ui.Text(text).Style(
			s.FontSize(design.FontCaption), s.FontWeight(500),
			s.TextColor(foreground), s.SingleLine(true),
		)
	})
}

// chipColors 返回某种语气对应的底色与文字色。
//
// 参数 palette 是当前颜色板，tone 是语气。
func chipColors(palette design.Palette, tone Tone) (background, foreground s.Color) {
	switch tone {
	case TonePrimary:
		return palette.PrimaryContainer, palette.OnPrimaryContainer
	case ToneSecondary:
		return palette.SecondaryContainer, palette.OnSecondaryContainer
	case ToneTertiary:
		return palette.TertiaryContainer, palette.OnTertiaryContainer
	case ToneError:
		return palette.ErrorContainer, palette.OnErrorContainer
	case ToneWarning:
		return palette.PrimaryContainer, palette.OnPrimaryContainer
	default:
		return palette.SurfaceContainerHigh, palette.OnSurfaceVariant
	}
}
