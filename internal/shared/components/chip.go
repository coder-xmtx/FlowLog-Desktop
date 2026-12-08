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
	// ToneTertiary 是第三色芯片：用于「已复习」「已完成」这类正向状态。
	ToneTertiary
	// ToneError 是错误芯片：过期、失败。
	ToneError
)

// Chip 是一枚 Material 3 的标签芯片。
//
// 参数 text 是内容，tone 决定配色；返回的芯片是固定高度的胶囊，
// 不会因为父容器的拉伸而变形。
func Chip[V ui.StringValue](text V, tone Tone) ui.Element {
	p := design.PaletteOf()
	bg, fg := chipColors(p, tone)
	return ui.Row().Style(
		s.Padding(3, 10), s.Radius(design.RadiusXS), s.Background(bg),
		s.Align(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(s.FontSize(design.FontCaption), s.FontWeight(500), s.TextColor(fg), s.SingleLine(true))
	})
}

// chipColors 返回某个语气对应的底色与文字色。
func chipColors(p design.Palette, tone Tone) (bg, fg s.Color) {
	switch tone {
	case TonePrimary:
		return p.PrimaryContainer, p.OnPrimaryContainer
	case ToneSecondary:
		return p.SecondaryContainer, p.OnSecondaryContainer
	case ToneTertiary:
		return p.TertiaryContainer, p.OnTertiaryContainer
	case ToneError:
		return p.ErrorContainer, p.OnErrorContainer
	default:
		return p.SurfaceContainerHigh, p.OnSurfaceVariant
	}
}
