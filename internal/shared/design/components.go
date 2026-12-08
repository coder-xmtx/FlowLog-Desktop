package design

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SegmentOption 是图标分段控件的一段：一个图标加一个标签。
type SegmentOption struct {
	// Icon 是小图标，可为 nil。
	Icon *ui.SVG
	// Label 是文字。
	Label string
}

// IconSegmented 是带图标的分段控件，用于外观这类三选一。
//
// 参数 key 是稳定身份，choice 绑定选中的下标，opts 是各段的图标与文字。
func IconSegmented(key any, choice *ui.Signal[int], width float32, opts ...SegmentOption) ui.Element {
	p := PaletteOf()
	parts := ui.SegmentedBase(choice)
	track := parts.Group.Key(key).Style(
		s.Height(44), s.Width(width), s.Padding(4), s.Radius(RadiusFull),
		s.Gap(2), s.NoShrink(true), s.Background(p.SurfaceContainerHigh),
	)

	track.Children(func() {
		for i, opt := range opts {
			i, opt := i, opt
			selected := func() bool { return choice.Get() == i }
			seg := parts.Segment()
			seg.Style(
				s.Grow(1), s.Height(36), s.Radius(RadiusFull), s.Gap(8),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(p.Primary.Alpha(0.06))),
				s.Dynamic(func() s.Attr {
					if !selected() {
						return s.Attr{}
					}
					bg := s.LightDark(Light().SurfaceContainerLowest, Dark().SurfaceContainerHighest)
					return s.Of(s.Background(bg), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(23, 32, 74, 0.12)}))
				}),
			)
			seg.Children(func() {
				fg := func() s.Color {
					if selected() {
						return p.OnSurface
					}
					return p.OnSurfaceVariant
				}
				if opt.Icon != nil {
					ui.Icon(opt.Icon).Style(s.FontSize(FontLead), s.TextColor(fg))
				}
				ui.Text(opt.Label).Style(s.FontSize(FontSmall), s.FontWeight(500),
					s.TextColor(fg), s.SingleLine(true))
			})
		}
	})
	return track
}

// MenuButton 是弹层里的一项：整行宽、左对齐、hover 浮起一层底色。
//
// 参数 key 是稳定身份，label 是文字，on 是点击动作。
func MenuButton[V ui.StringValue](key any, label V, on func()) ui.Element {
	p := PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 10), s.Radius(RadiusXS), s.NoShrink(true),
		HoverLayer(p.OnSurface),
	)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(FontBody), s.TextColor(p.OnSurface), s.Grow(1), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// KVRow 是设置页里的一行：左边固定宽度的标签，右边内容。
//
// 参数 label 是短标签，value 构建右侧内容。
func KVRow(label string, value func()) ui.Element {
	p := PaletteOf()
	return ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(8, 0)).Children(func() {
		ui.Text(label).Style(s.FontSize(FontBody), s.TextColor(p.OnSurfaceVariant),
			s.Width(96), s.NoShrink(true))
		value()
	})
}

// FirstLine 取多行文本的第一行，用于列表里的一行摘要。
func FirstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	return strings.TrimSpace(text)
}

// HoverLayer 是 MD3 的 state layer：鼠标悬停时在底色上叠一层低透明度的强调色。
//
// 1.0 里交互状态是样式属性，所以这里返回一条属性，直接放进 Style 里，
// 由引擎自己判断悬停，不必再每帧读 Hovered()。
//
// 注意它替换的是背景本身，而不是在已有背景上再叠一层：用在本来没有底色的
// 元素上（文字按钮、菜单项、列表行）。有实底色的按钮要用底色与强调色的
// 混合色，像 FilledButton 那样写。
func HoverLayer(tint s.Color) s.Attr {
	return s.Hover(s.Background(tint.Alpha(0.08)))
}
