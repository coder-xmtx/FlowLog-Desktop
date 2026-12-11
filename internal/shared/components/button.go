// Package components 是流记的通用界面组件：按钮、卡片、对话框、导航项等。
//
// 它们不认识业务，只接收数据与回调；各 feature 的页面用它们拼界面，
// 保证整个应用的手感一致。所有尺寸都从 internal/shared/design 取。
//
// 按钮的图标与文字不单独指定颜色，而是由按钮本身设置 TextColor：这样悬停、
// 按下与禁用状态能统一改变整颗按钮的颜色（子元素继承），不会出现“背景变灰、
// 文字还是主色”的对比度问题。
package components

import (
	"flowlog-desktop/internal/shared/design"

	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconButton 是一个只有图标的方形按钮。
//
// 参数 key 是稳定身份（自动化与测试用它找元素），label 同时作为无障碍名称
// 与悬停提示，svg 是图标，onClick 是点击动作。悬停时浮现一层 state layer。
func IconButton[V ui.StringValue](key any, label V, svg *ui.SVG, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(design.IconButtonSize), s.Height(design.IconButtonSize),
		s.Radius(design.IconButtonSize/2),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.TextColor(palette.OnSurfaceVariant),
		s.Hover(s.Background(palette.OnSurface.Alpha(0.08)), s.TextColor(palette.OnSurface)),
		s.Pressed(s.Background(palette.OnSurface.Alpha(0.12))),
	)
	button.Children(func() {
		ui.Icon(svg).Style(s.Width(design.FontHeading), s.Height(design.FontHeading))
	})
	return button.OnClick(onClick)
}

// FilledButton 是 MD3 的主要按钮：主色实底、胶囊形。
//
// 参数 key 是稳定身份，label 是文字，svg 可为 nil（没有图标），onClick 是点击动作。
func FilledButton[V ui.StringValue](key any, label V, svg *ui.SVG, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(design.ButtonHeight), s.Padding(0, 20), s.Radius(design.RadiusFull),
		s.Gap(8), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(palette.Primary), s.TextColor(palette.OnPrimary),
		s.Hover(s.Background(palette.Primary.Mix(palette.OnPrimary, 0.10))),
		s.Pressed(s.Background(palette.Primary.Mix(palette.OnPrimary, 0.20))),
		// 禁用时整体降低不透明度：MyGo 的状态样式不会改变子元素单独设置的颜色，
		// 所以不做“灰底 + 灰字”，而是像 MD3 那样让整颗按钮变淡。
		s.Disabled(s.Opacity(0.45)),
	)
	button.Children(func() {
		buttonContent(svg, label, design.FontBody, true)
	})
	return button.OnClick(onClick)
}

// DangerButton 是红色的实底按钮，用于确认删除这类不可撤销的动作。
//
// 参数 key 是稳定身份，label 是文字，onClick 是点击动作。
func DangerButton[V ui.StringValue](key any, label V, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(design.ButtonHeight), s.Padding(0, 20), s.Radius(design.RadiusFull),
		s.Gap(8), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(palette.Error), s.TextColor(palette.OnError),
		s.Hover(s.Background(palette.Error.Mix(palette.OnError, 0.10))),
		s.Pressed(s.Background(palette.Error.Mix(palette.OnError, 0.20))),
	)
	button.Children(func() {
		ui.Text(label).Style(
			s.FontSize(design.FontBody), s.FontWeight(600), s.SingleLine(true),
		)
	})
	return button.OnClick(onClick)
}

// TonalButton 是 MD3 的次级按钮：辅色容器底、深一层的文字。
//
// 参数含义同 FilledButton。
func TonalButton[V ui.StringValue](key any, label V, svg *ui.SVG, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(design.ButtonHeight), s.Padding(0, 18), s.Radius(design.RadiusFull),
		s.Gap(8), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(palette.SecondaryContainer), s.TextColor(palette.OnSecondaryContainer),
		s.Hover(s.Background(palette.SecondaryContainer.Mix(palette.OnSecondaryContainer, 0.08))),
		s.Pressed(s.Background(palette.SecondaryContainer.Mix(palette.OnSecondaryContainer, 0.16))),
		s.Disabled(s.Background(palette.SurfaceContainerHighest), s.TextColor(palette.OnSurfaceVariant)),
	)
	button.Children(func() {
		buttonContent(svg, label, design.FontBody, true)
	})
	return button.OnClick(onClick)
}

// OutlinedButton 是 MD3 的描边按钮，用于次要但需要边框的动作。
//
// 参数含义同 FilledButton。
func OutlinedButton[V ui.StringValue](key any, label V, svg *ui.SVG, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(design.ButtonHeight), s.Padding(0, 18), s.Radius(design.RadiusFull),
		s.Gap(8), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(1), s.BorderColor(palette.Outline),
		s.TextColor(palette.Primary),
		s.Hover(s.Background(palette.Primary.Alpha(0.08))),
		s.Pressed(s.Background(palette.Primary.Alpha(0.12))),
		s.Disabled(s.BorderColor(palette.OutlineVariant), s.TextColor(palette.OnSurfaceVariant)),
	)
	button.Children(func() {
		buttonContent(svg, label, design.FontBody, true)
	})
	return button.OnClick(onClick)
}

// TextButton 是 MD3 的文字按钮：无底色，只有文字与悬停的 state layer。
//
// 参数 key 是稳定身份，label 是文字，onClick 是点击动作。
func TextButton[V ui.StringValue](key any, label V, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 14), s.Radius(design.RadiusFull),
		s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(palette.Primary),
		s.Hover(s.Background(palette.Primary.Alpha(0.08))),
		s.Pressed(s.Background(palette.Primary.Alpha(0.12))),
		s.Disabled(s.TextColor(palette.OnSurfaceVariant)),
	)
	button.Children(func() {
		ui.Text(label).Style(
			s.FontSize(design.FontSmall), s.FontWeight(600), s.SingleLine(true),
		)
	})
	return button.OnClick(onClick)
}

// DangerTextButton 是红色的文字按钮，用于“删除”这类破坏性动作。
//
// 参数 key 是稳定身份，label 是文字，onClick 是点击动作。
func DangerTextButton[V ui.StringValue](key any, label V, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 14), s.Radius(design.RadiusFull),
		s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(palette.Error),
		s.Hover(s.Background(palette.Error.Alpha(0.08))),
		s.Pressed(s.Background(palette.Error.Alpha(0.12))),
	)
	button.Children(func() {
		ui.Text(label).Style(
			s.FontSize(design.FontSmall), s.FontWeight(600), s.SingleLine(true),
		)
	})
	return button.OnClick(onClick)
}

// MenuButton 是弹层里的一项：整行宽、左对齐、悬停浮起一层底色。
//
// 参数 key 是稳定身份，label 是文字，onClick 是点击动作。
func MenuButton[V ui.StringValue](key any, label V, onClick func()) ui.Element {
	palette := design.PaletteOf()
	button := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 10), s.Radius(design.RadiusXS),
		s.NoShrink(true), s.Align(s.Center),
		s.TextColor(palette.OnSurface),
		s.Hover(s.Background(palette.OnSurface.Alpha(0.08))),
	)
	button.Children(func() {
		ui.Text(label).Style(
			s.FontSize(design.FontSmall), s.Grow(1), s.SingleLine(true),
		)
	})
	return button.OnClick(onClick)
}

// BusyButton 是“进行中”的按钮样式：加载指示器加文字，不可点击。
//
// 参数 label 是按钮上显示的进行中文字。
func BusyButton(label string) ui.Element {
	palette := design.PaletteOf()
	return ui.Row().Style(
		s.Height(design.ButtonHeight), s.Padding(0, 18), s.Radius(design.RadiusFull),
		s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(palette.OutlineVariant),
	).Children(func() {
		loading.Arc(loading.Options{Size: 16, Color: palette.Primary})
		ui.Text(label).Style(
			s.FontSize(design.FontBody), s.FontWeight(600),
			s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true),
		)
	})
}

// buttonContent 生成按钮内部的图标与文字；颜色由按钮的 TextColor 继承。
//
// 参数 svg 为 nil 时只画文字；label 是按钮文字；size 是文字字号；
// withIcon 为真时在文字前画图标。图标相对文字略大，并按字号比例下移，
// 使图标的视觉中心与文字墨迹中心对齐（见 IconText 的说明）。
func buttonContent[V ui.StringValue](svg *ui.SVG, label V, size float32, withIcon bool) {
	if svg == nil || !withIcon {
		ui.Text(label).Style(
			s.FontSize(size), s.FontWeight(600), s.SingleLine(true),
		)
		return
	}
	ui.Icon(svg).Style(
		s.Width(size*design.IconTextSizeRatio), s.Height(size*design.IconTextSizeRatio),
		s.Y(design.IconOpticalShift(size)),
	)
	ui.Text(label).Style(
		s.FontSize(size), s.FontWeight(600), s.SingleLine(true),
	)
}

// SegmentOption 是图标分段控件的一段：一个图标加一个标签。
type SegmentOption struct {
	// Icon 是段的图标，可为 nil。
	Icon *ui.SVG
	// Label 是段的文字。
	Label string
}

// IconSegmentedButton 是带图标的分段控件，用于外观、语言这类少量选项。
//
// 参数 key 是稳定身份，choice 绑定选中项下标，width 是控件宽度，
// opts 是各段的图标与文字。
func IconSegmentedButton(key any, choice *ui.Signal[int], width float32, opts ...SegmentOption) ui.Element {
	palette := design.PaletteOf()
	parts := ui.SegmentedBase(choice)
	track := parts.Group.Key(key).Style(
		s.Height(44), s.Width(width), s.Padding(4), s.Radius(design.RadiusFull),
		s.Gap(2), s.NoShrink(true), s.Background(palette.SurfaceContainerHigh),
	)
	selectedSurface := s.LightDark(design.Light().SurfaceContainerLowest, design.Dark().SurfaceContainerHighest)

	track.Children(func() {
		for index, option := range opts {
			selected := func() bool { return choice.Get() == index }
			segment := parts.Segment()
			segment.Style(
				s.Grow(1), s.Height(36), s.Radius(design.RadiusFull), s.Gap(8),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(palette.Primary.Alpha(0.06))),
				s.Dynamic(func() s.Attr {
					if !selected() {
						return s.Attr{}
					}
					return s.Of(
						s.Background(selectedSurface),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(23, 32, 74, 0.12)}),
					)
				}),
			)
			segment.Children(func() {
				foreground := func() s.Color {
					if selected() {
						return palette.OnSurface
					}
					return palette.OnSurfaceVariant
				}
				if option.Icon != nil {
					ui.Icon(option.Icon).Style(
						s.Width(design.FontLead), s.Height(design.FontLead),
						s.TextColor(foreground),
					)
				}
				ui.Text(option.Label).Style(
					s.FontSize(design.FontSmall), s.FontWeight(500),
					s.TextColor(foreground), s.SingleLine(true),
				)
			})
		}
	})
	return track
}
