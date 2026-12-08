package components

import (
	"flowlog-desktop/internal/shared/design"

	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconButton 是一个只有图标的方形按钮。
//
// 参数 key 是稳定身份，label 同时作为无障碍名称与提示，on 是点击动作。
// 悬停时浮现一层强调色的 state layer。
func IconButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := design.PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(36), s.Height(36), s.Radius(18),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		design.HoverLayer(p.OnSurface),
	)
	b.Children(func() {
		ui.Icon(icon).Style(s.FontSize(design.FontLead), s.TextColor(p.OnSurfaceVariant))
	})
	return b.OnClick(on)
}

// FilledButton 是 MD3 的主要按钮：主色实底、胶囊形。
//
// 参数 key 是稳定身份，label 是文字，icon 可为 nil，on 是点击动作。
func FilledButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := design.PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(40), s.Padding(0, 20), s.Radius(design.RadiusFull), s.Gap(8), s.NoShrink(true),
		s.Background(p.Primary),
		s.Hover(s.Background(p.Primary.Mix(p.OnPrimary, 0.10))),
		s.Pressed(s.Background(p.Primary.Mix(p.OnPrimary, 0.20))),
		s.Disabled(s.Background(p.SurfaceContainerHighest)),
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(design.FontLead), s.TextColor(p.OnPrimary))
		}
		ui.Text(label).Style(s.FontSize(design.FontBody), s.FontWeight(600), s.TextColor(p.OnPrimary), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// TonalButton 是 MD3 的次级按钮：辅色容器底、主色文字。
//
// 参数含义同 FilledButton。
func TonalButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := design.PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(40), s.Padding(0, 18), s.Radius(design.RadiusFull), s.Gap(8), s.NoShrink(true),
		s.Background(p.SecondaryContainer),
		s.Hover(s.Background(p.SecondaryContainer.Mix(p.OnSecondaryContainer, 0.08))),
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(design.FontLead), s.TextColor(p.OnSecondaryContainer))
		}
		ui.Text(label).Style(s.FontSize(design.FontBody), s.FontWeight(600),
			s.TextColor(p.OnSecondaryContainer), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// TextButton 是 MD3 的文字按钮：无底色，只有文字与 hover 的 state layer。
func TextButton[V ui.StringValue](key any, label V, on func()) ui.Element {
	p := design.PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 14), s.Radius(design.RadiusFull), s.NoShrink(true),
		design.HoverLayer(p.Primary),
	)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(design.FontSmall), s.FontWeight(600), s.TextColor(p.Primary), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// DangerTextButton 是红色的文字按钮，用于「删除」这类破坏性动作。
func DangerTextButton[V ui.StringValue](key any, label V, on func()) ui.Element {
	p := design.PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 14), s.Radius(design.RadiusFull), s.NoShrink(true),
		design.HoverLayer(p.Error),
	)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(design.FontSmall), s.FontWeight(600), s.TextColor(p.Error), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// OutlinedButton 是 MD3 的描边按钮，用于次要但需要边框的动作。
func OutlinedButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := design.PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(40), s.Padding(0, 18), s.Radius(design.RadiusFull), s.Gap(8), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(p.Outline),
		design.HoverLayer(p.Primary),
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(design.FontLead), s.TextColor(p.Primary))
		}
		ui.Text(label).Style(s.FontSize(design.FontBody), s.FontWeight(600), s.TextColor(p.Primary), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// BusyButton 是一个「进行中」的按钮样式：加载指示器 + 文字，不可点击。
//
// 用于「更新中」这类操作已经开始的场合，代替把按钮直接换成进度条。
func BusyButton(label string) ui.Element {
	p := design.PaletteOf()
	return ui.Row().Style(
		s.Height(design.ControlHeight), s.Padding(0, 18), s.Radius(design.RadiusFull), s.Gap(8),
		s.Align(s.Center), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(p.OutlineVariant),
	).Children(func() {
		loading.Arc(loading.Options{Size: 16, Color: p.Primary})
		ui.Text(label).Style(s.FontSize(design.FontBody), s.FontWeight(600),
			s.TextColor(p.OnSurfaceVariant), s.SingleLine(true))
	})
}

// MenuButton 是弹层里的一项：整行宽、左对齐、hover 浮起一层底色。
//
// 参数 key 是稳定身份，label 是文字，on 是点击动作。
func MenuButton[V ui.StringValue](key any, label V, on func()) ui.Element {
	p := design.PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 10), s.Radius(design.RadiusXS), s.NoShrink(true),
		design.HoverLayer(p.OnSurface),
	)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurface), s.Grow(1), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// SegmentOption 是图标分段控件的一段：一个图标加一个标签。
type SegmentOption struct {
	// Icon 是小图标，可为 nil。
	Icon *ui.SVG
	// Label 是文字。
	Label string
}

// IconSegmentedButton 是带图标的分段控件，用于外观这类三选一
//
// 参数 key 是稳定身份，choice 绑定选中的下标，opts 是各段的图标与文字
func IconSegmentedButton(key any, choice *ui.Signal[int], width float32, opts ...SegmentOption) ui.Element {
	p := design.PaletteOf()
	parts := ui.SegmentedBase(choice)
	track := parts.Group.Key(key).Style(
		s.Height(44), s.Width(width), s.Padding(4), s.Radius(design.RadiusFull),
		s.Gap(2), s.NoShrink(true), s.Background(p.SurfaceContainerHigh),
	)

	track.Children(func() {
		for i, opt := range opts {
			selected := func() bool { return choice.Get() == i }
			seg := parts.Segment()
			seg.Style(
				s.Grow(1), s.Height(36), s.Radius(design.RadiusFull), s.Gap(8),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(p.Primary.Alpha(0.06))),
				s.Dynamic(func() s.Attr {
					if !selected() {
						return s.Attr{}
					}
					bg := s.LightDark(design.Light().SurfaceContainerLowest, design.Dark().SurfaceContainerHighest)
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
					ui.Icon(opt.Icon).Style(s.FontSize(design.FontLead), s.TextColor(fg))
				}
				ui.Text(opt.Label).Style(s.FontSize(design.FontSmall), s.FontWeight(500),
					s.TextColor(fg), s.SingleLine(true))
			})
		}
	})
	return track
}
