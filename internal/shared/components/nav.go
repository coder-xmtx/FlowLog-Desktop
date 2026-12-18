package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavItemProps 是侧边栏导航项的参数。
type NavItemProps struct {
	// Key 是稳定身份，自动化与测试用它找元素，不随界面语言变化。
	Key string
	// Icon 是导航项左侧的图标。
	Icon *ui.SVG
	// Label 是导航项文字。
	Label string
	// Badge 是右侧的数字徽标，小于等于 0 时不显示。
	Badge int
	// Active 表示这一项是当前页。
	Active bool
	// OnClick 是点击动作。
	OnClick func()
}

// NavItem 是侧边栏里的一个导航项：圆角胶囊、图标加文字，可带数字徽标。
//
// 参数 props 见 NavItemProps。选中态用主色容器底与深一层的文字色，
// 悬停态用 state layer，二者都不改变尺寸。
func NavItem(props NavItemProps) ui.Element {
	palette := design.PaletteOf()
	foreground := func() s.Color {
		if props.Active {
			return palette.OnPrimaryContainer
		}
		return palette.OnSurfaceVariant
	}

	// 悬停样式按是否选中分开：选中项悬停时只是在主色容器上微微加深，
	// 不能再用通用的半透明 state layer，否则会把选中底色整块替换掉，
	// 看起来像又变了一种样式（这是旧版悬停异常的原因）。
	item := ui.ButtonBase().Key(props.Key).Label(props.Label).Style(
		s.Height(design.NavItemHeight),
		s.Padding(0, 12),
		s.Radius(design.RadiusFull),
		s.Gap(10),
		s.NoShrink(true),
		s.Align(s.Center),
		s.TextColor(foreground),
		s.Dynamic(func() s.Attr {
			if props.Active {
				return s.Of(
					s.Background(palette.PrimaryContainer),
					s.Hover(s.Background(palette.PrimaryContainer.Mix(palette.OnPrimaryContainer, 0.10))),
					s.Pressed(s.Background(palette.PrimaryContainer.Mix(palette.OnPrimaryContainer, 0.16))),
				)
			}
			return s.Of(
				s.Background(s.Transparent),
				s.Hover(s.Background(palette.OnSurface.Alpha(0.08))),
				s.Pressed(s.Background(palette.OnSurface.Alpha(0.12))),
			)
		}),
	)

	item.Children(func() {
		ui.Icon(props.Icon).Style(
			s.Width(design.FontHeading), s.Height(design.FontHeading),
			s.Y(design.IconOpticalShift(design.FontBody)),
		)
		ui.Text(props.Label).Style(
			s.FontSize(design.FontBody), s.FontWeight(600),
			s.Grow(1), s.SingleLine(true),
		)
		if props.Badge > 0 {
			Chip(badgeText(props.Badge), ToneSecondary)
		}
	})

	item.OnClick(props.OnClick)
	return item
}

// ModeTabProps 是标题栏模式页签的参数。
type ModeTabProps struct {
	// Key 是稳定身份，不随界面语言变化。
	Key string
	// Icon 是页签图标。
	Icon *ui.SVG
	// Label 是页签文字。
	Label string
	// Active 表示这个模式正在显示。
	Active bool
	// OnClick 是点击动作。
	OnClick func()
}

// ModeTab 是标题栏中间的模式页签（记录模式 / 文稿模式 / 设置）。
//
// 参数 props 见 ModeTabProps。它只是图标加文字：选中时文字与图标变为主色，
// 未选中时是次要文字色，悬停时颜色加深；没有底色块，也不改变布局尺寸。
func ModeTab(props ModeTabProps) ui.Element {
	palette := design.PaletteOf()
	foreground := func() s.Color {
		if props.Active {
			return palette.Primary
		}
		return palette.OnSurfaceVariant
	}

	// 模式切换不做成“按钮”：平时只是图标 + 文字，选中时变为主色，
	// 悬停时颜色加深一点，没有底色块也没有 tooltip。
	tab := ui.ButtonBase().Key(props.Key).Label(props.Label).Style(
		s.Height(30),
		s.Padding(0, 8),
		s.Radius(design.RadiusXS),
		s.Gap(6),
		s.NoShrink(true),
		s.Align(s.Center),
		s.TextColor(foreground),
		s.Hover(s.TextColor(palette.OnSurface)),
	)

	tab.Children(func() {
		ui.Icon(props.Icon).Style(
			s.Width(design.FontBody), s.Height(design.FontBody),
			s.Y(design.IconOpticalShift(design.FontSmall)),
		)
		ui.Text(props.Label).Style(
			s.FontSize(design.FontSmall), s.FontWeight(600), s.SingleLine(true),
		)
	})

	tab.OnClick(props.OnClick)
	return tab
}

// badgeText 把徽标数字写成不超过两位的短文本。
//
// 参数 value 是数字；超过 99 时显示 "99+"，避免侧边栏宽度被撑开。
func badgeText(value int) string {
	if value > 99 {
		return "99+"
	}
	return itoa(value)
}

// itoa 是 strconv.Itoa 的小包装，避免组件层为了一个数字引入更多依赖。
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 4)
	for value > 0 {
		digits = append(digits, byte('0'+value%10))
		value /= 10
	}
	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}
	return string(digits)
}
