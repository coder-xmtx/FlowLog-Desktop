package design

import (
	"strings"

	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo/plugins/loading"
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
		s.Padding(20), s.Gap(14), s.Radius(RadiusMD),
		s.Background(s.LightDark(Light().SurfaceContainerLowest, Dark().SurfaceContainer)),
		lightShadow,
	)
	return ui.Column().Style(st).Children(body)
}

// PageHeader 是页面顶部的标题区：左边标题与副标题，右边操作。
//
// 参数 title 是页面名，subtitle 是一行说明（可为空），actions 构建右侧操作。
// 窗口窄时（内容区放不下两侧）自动改成上下两行，标题不会被挤没。
func PageHeader(title string, subtitle func() string, actions func()) ui.Element {
	p := PaletteOf()
	size := ui.Current().Size()
	stacked := func() bool { return size.Get().Width < 1020 }

	titleBlock := func() {
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(FontTitle), s.FontWeight(600), s.LetterSpacing(-0.3),
				s.SingleLine(true), s.TextColor(p.OnSurface))
			ui.Show(func() bool { return subtitle() != "" }, func() {
				ui.Text(subtitle).Style(s.FontSize(FontBody), s.TextColor(p.OnSurfaceVariant), s.SingleLine(true))
			})
		})
	}

	root := ui.Column()
	root.Children(func() {
		if actions == nil {
			ui.Row().Style(s.Align(s.Center), s.Padding(28, 32, 16)).Children(titleBlock)
			return
		}
		ui.Show(stacked, func() {
			ui.Column().Style(s.Gap(12), s.Padding(24, 28, 14)).Children(func() {
				ui.Row().Children(titleBlock)
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(actions)
			})
		}, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(28, 32, 16)).Children(func() {
				titleBlock()
				actions()
			})
		})
	})
	return root
}

// SectionCard 是带小标题的卡片，设置页与首页的区块都用它。
//
// 参数 title 是区块标题，hint 是标题右侧的浅色补充（可为空），body 构建内容。
func SectionCard(title, hint string, body func()) ui.Element {
	p := PaletteOf()
	return Card(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.FontSize(FontLead), s.FontWeight(600), s.TextColor(p.OnSurface))
			if hint != "" {
				ui.Text(hint).Style(s.FontSize(FontCaption), s.TextColor(p.OnSurfaceVariant))
			}
		})
		body()
	})
}

// Dialog 是 Material 3 的弹窗：半透明遮罩 + 高一层容器色的面板 + 28 圆角。
//
// 参数 open 控制显示，body 在面板里构建内容。点遮罩或按 Esc 会把它设为 false。
func Dialog(open *ui.Signal[bool], body func()) {
	p := PaletteOf()
	ui.DialogBase(open, func(back, panel ui.Element) {
		back.Style(s.Background(s.RGBA(6, 10, 28, 0.42)))
		panel.Style(
			s.Padding(24), s.Gap(18), s.Radius(RadiusLG),
			s.Background(p.SurfaceContainerHigh), s.MaxWidth(720),
			s.Shadow(s.BoxShadow{Y: 24, Blur: 48, Color: s.RGBA(6, 10, 28, 0.24)}),
		)
		panel.Children(body)
	})
}

// Confirm 是一个 Material 3 的确认弹窗。
//
// 参数 open 控制显示，title 与 message 是标题与正文，yes 是确认按钮文字，
// onYes 在点确认时执行；取消、Esc、点遮罩都只是关掉它。
func Confirm(open *ui.Signal[bool], title, message, yes string, onYes func()) {
	p := PaletteOf()
	Dialog(open, func() {
		ui.Text(title).Style(s.FontSize(FontHeading), s.FontWeight(600), s.TextColor(p.OnSurface))
		ui.Text(message).Style(s.FontSize(FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.55))
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(4, 0, 0)).Children(func() {
			ui.Spacer()
			TextButton("confirm-cancel", locales.CommonCancel(), func() { open.Set(false) })
			FilledButton("confirm-yes", yes, nil, func() {
				open.Set(false)
				if onYes != nil {
					onYes()
				}
			})
		})
	})
}

// Divider 是一条 1 DIP 的分隔线，颜色用最弱的描边色。
func Divider() ui.Element {
	return ui.Box().Style(s.Height(1), s.Background(PaletteOf().OutlineVariant), s.Margin(2, 0))
}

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
	p := PaletteOf()
	bg, fg := chipColors(p, tone)
	return ui.Row().Style(
		s.Padding(3, 10), s.Radius(RadiusXS), s.Background(bg),
		s.Align(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Text(text).Style(s.FontSize(FontCaption), s.FontWeight(500), s.TextColor(fg), s.SingleLine(true))
	})
}

// chipColors 返回某个语气对应的底色与文字色。
func chipColors(p Palette, tone Tone) (bg, fg s.Color) {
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

// EmptyState 是空列表时的引导：图标、说明和一颗按钮。
//
// 参数 icon 是顶部图标，title 与 desc 是两行说明，action 是按钮文字
// （空字符串表示不显示按钮），on 是按钮动作。
func EmptyState(icon *ui.SVG, title, desc, action string, on func()) ui.Element {
	p := PaletteOf()
	return ui.Column().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Padding(12, 16), s.Gap(12),
	).Children(func() {
		ui.Box().Style(s.Width(56), s.Height(56), s.Radius(28), s.Background(p.SurfaceContainerHigh),
			s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(icon).Style(s.FontSize(24), s.TextColor(p.OnSurfaceVariant))
		})
		ui.Text(title).Style(s.FontSize(FontLead), s.FontWeight(600), s.TextColor(p.OnSurface))
		if desc != "" {
			ui.Text(desc).Style(s.FontSize(FontBody), s.TextColor(p.OnSurfaceVariant),
				s.TextAlign(s.Center), s.MaxWidth(380), s.LineHeight(1.5))
		}
		if action != "" && on != nil {
			TonalButton("empty-action", action, nil, on)
		}
	})
}

// 勾选框的尺寸常量，用来把它和旁边的文字对齐。
const (
	// checkboxSize 是 MyGo 勾选框方框的边长（主题 Space(4)）。
	checkboxSize = 16
	// checkboxNudge 是勾选框的光学微调：中文的墨迹中心比行盒中心低约 1 DIP。
	checkboxNudge = 1
	// pointCheckboxOffset 是要点行里勾选框的下移量，让方框居中于第一行文字。
	pointCheckboxOffset = (FontBody*1.45 - checkboxSize) / 2
)

// Checkbox 构建一个和右侧文字视觉对齐的勾选框。
//
// 参数 key 是它在当前列表里的稳定身份，checked 是绑定状态，
// label 是给读屏与自动化用、界面上不显示的文字。
func Checkbox(key any, checked *ui.Signal[bool], label string) ui.Element {
	return ui.Checkbox(checked, "").Key(key).Label(label).Style(s.Y(checkboxNudge))
}

// CheckboxOffset 返回要点行里勾选框需要的下移量。
func CheckboxOffset() float32 { return pointCheckboxOffset }

// IconButton 是一个只有图标的方形按钮。
//
// 参数 key 是稳定身份，label 同时作为无障碍名称与提示，on 是点击动作。
// 悬停时浮现一层强调色的 state layer。
func IconButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(36), s.Height(36), s.Radius(18),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		HoverLayer(p.OnSurface),
	)
	b.Children(func() {
		ui.Icon(icon).Style(s.FontSize(FontLead), s.TextColor(p.OnSurfaceVariant))
	})
	return b.OnClick(on)
}

// FilledButton 是 MD3 的主要按钮：主色实底、胶囊形。
//
// 参数 key 是稳定身份，label 是文字，icon 可为 nil，on 是点击动作。
func FilledButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(40), s.Padding(0, 20), s.Radius(RadiusFull), s.Gap(8), s.NoShrink(true),
		s.Background(p.Primary),
		s.Hover(s.Background(p.Primary.Mix(p.OnPrimary, 0.10))),
		s.Pressed(s.Background(p.Primary.Mix(p.OnPrimary, 0.20))),
		s.Disabled(s.Background(p.SurfaceContainerHighest)),
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(FontLead), s.TextColor(p.OnPrimary))
		}
		ui.Text(label).Style(s.FontSize(FontBody), s.FontWeight(600), s.TextColor(p.OnPrimary), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// TonalButton 是 MD3 的次级按钮：辅色容器底、主色文字。
//
// 参数含义同 FilledButton。
func TonalButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(40), s.Padding(0, 18), s.Radius(RadiusFull), s.Gap(8), s.NoShrink(true),
		s.Background(p.SecondaryContainer),
		s.Hover(s.Background(p.SecondaryContainer.Mix(p.OnSecondaryContainer, 0.08))),
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(FontLead), s.TextColor(p.OnSecondaryContainer))
		}
		ui.Text(label).Style(s.FontSize(FontBody), s.FontWeight(600),
			s.TextColor(p.OnSecondaryContainer), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// TextButton 是 MD3 的文字按钮：无底色，只有文字与 hover 的 state layer。
func TextButton[V ui.StringValue](key any, label V, on func()) ui.Element {
	p := PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 14), s.Radius(RadiusFull), s.NoShrink(true),
		HoverLayer(p.Primary),
	)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(FontSmall), s.FontWeight(600), s.TextColor(p.Primary), s.SingleLine(true))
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

// DangerTextButton 是红色的文字按钮，用于「删除」这类破坏性动作。
func DangerTextButton[V ui.StringValue](key any, label V, on func()) ui.Element {
	p := PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(36), s.Padding(0, 14), s.Radius(RadiusFull), s.NoShrink(true),
		HoverLayer(p.Error),
	)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(FontSmall), s.FontWeight(600), s.TextColor(p.Error), s.SingleLine(true))
	})
	return b.OnClick(on)
}

// OutlinedButton 是 MD3 的描边按钮，用于次要但需要边框的动作。
func OutlinedButton[V ui.StringValue](key any, label V, icon *ui.SVG, on func()) ui.Element {
	p := PaletteOf()
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(40), s.Padding(0, 18), s.Radius(RadiusFull), s.Gap(8), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(p.Outline),
		HoverLayer(p.Primary),
	)
	b.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(FontLead), s.TextColor(p.Primary))
		}
		ui.Text(label).Style(s.FontSize(FontBody), s.FontWeight(600), s.TextColor(p.Primary), s.SingleLine(true))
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

// FormatMinutes 把分钟数写成「45 分钟」「1 小时 20 分」。
func FormatMinutes(m int) string {
	switch {
	case m <= 0:
		return ""
	case m < 60:
		return locales.TimeMinutes(m)
	case m%60 == 0:
		return locales.TimeHours(m / 60)
	default:
		return locales.TimeHoursMinutes(m/60, m%60)
	}
}

// TopicLine 把章、节拼成一行面包屑文本。
func TopicLine(e model.Entry) string {
	return strings.Join(e.TopicParts(), "  ›  ")
}

// FirstLine 取多行文本的第一行，用于列表里的一行摘要。
func FirstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	return strings.TrimSpace(text)
}

// BusyButton 是一个「进行中」的按钮样式：加载指示器 + 文字，不可点击。
//
// 用于「更新中」这类操作已经开始的场合，代替把按钮直接换成进度条。
func BusyButton(label string) ui.Element {
	p := PaletteOf()
	return ui.Row().Style(
		s.Height(ControlHeight), s.Padding(0, 18), s.Radius(RadiusFull), s.Gap(8),
		s.Align(s.Center), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(p.OutlineVariant),
	).Children(func() {
		loading.Arc(loading.Options{Size: 16, Color: p.Primary})
		ui.Text(label).Style(s.FontSize(FontBody), s.FontWeight(600),
			s.TextColor(p.OnSurfaceVariant), s.SingleLine(true))
	})
}
