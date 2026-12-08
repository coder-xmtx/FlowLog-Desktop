package design

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 字号阶梯（Material 3 的 type scale 裁剪到桌面端需要的几档）。
//
// 层次来自「字号 + 字重」：大标题 32/600，页面标题 26/600，区块标题 16/600，
// 正文 14/400，说明 12/400，极小号 11/500。不要再在控件上写裸数字。
const (
	// FontDisplay 是首页问候语。
	FontDisplay float32 = 32
	// FontTitle 是页面标题。
	FontTitle float32 = 26
	// FontHero 是寄语、统计数字。
	FontHero float32 = 24
	// FontHeading 是弹窗标题。
	FontHeading float32 = 20
	// FontLead 是区块标题、空状态标题。
	FontLead float32 = 16
	// FontBody 是正文：要点、待办、备注。
	FontBody float32 = 14
	// FontSmall 是次要正文：科目、日期、设置项的值。
	FontSmall float32 = 13
	// FontCaption 是说明文字、徽标、按钮里的小字。
	FontCaption float32 = 12
	// FontTiny 是极小号：日历、版本号、字段标签。
	FontTiny float32 = 11
)

// 圆角阶梯（Material 3 的 shape scale）。
const (
	// RadiusXS 是芯片、小标签。
	RadiusXS float32 = 8
	// RadiusSM 是输入框、图标按钮。
	RadiusSM float32 = 12
	// RadiusMD 是卡片。
	RadiusMD float32 = 20
	// RadiusLG 是弹窗、大的图片容器。
	RadiusLG float32 = 28
	// RadiusFull 是胶囊形按钮。
	RadiusFull float32 = 999
)

// ControlHeight 是工具条里输入框、下拉框与按钮的统一高度。
//
// MyGo 的输入框默认按内容称高（约 33 DIP），比 40 的按钮矮一截，
// 放在同一行里会参差不齐；这里统一成 40。
const ControlHeight float32 = 40

// Theme 把颜色板组装成 MyGo 的主题。
//
// MyGo 每帧都会用「跟随系统 + 桌面偏好」的默认主题重建上下文，
// 所以调用方每帧从 LightTheme/DarkTheme 出发，先套 WithPreferences（对比度、
// 字号缩放、减少动效），再用这里的角色覆盖色板。
//
// 参数 p 是颜色板，prefs 是桌面偏好，返回可直接 SetTheme 的主题。
func Theme(p Palette, prefs ui.Preferences) *ui.Theme {
	base := ui.LightTheme()
	if p.Dark {
		base = ui.DarkTheme()
	}
	t := *base.WithPreferences(prefs)

	t.Background = p.Background
	// 输入框、普通按钮的底色用高一层的容器，hover/pressed 再深一档。
	t.Surface = p.SurfaceContainerHigh
	t.SurfaceHover = p.SurfaceContainerHighest
	t.SurfacePressed = p.SurfaceContainer
	t.Border = p.OutlineVariant
	t.Text = p.OnSurface
	t.TextMuted = p.OnSurfaceVariant

	t = *t.WithAccent(p.Primary)
	// MD3 的主色是浅靛蓝时，白字对比度不够；主色文字统一用 OnPrimary。
	t.AccentText = p.OnPrimary
	t.AccentHover = p.Primary.Mix(p.OnPrimary, 0.12)
	t.AccentPressed = p.Primary.Mix(p.OnPrimary, 0.22)
	t.InactiveAccent = p.SurfaceContainerHighest

	t.Danger = p.Error
	t.Success = p.Tertiary
	t.Warning = s.Hex("#B26A00")
	if p.Dark {
		t.Warning = s.Hex("#FFB95C")
	}
	t.Selection = p.PrimaryContainer
	t.Focus = p.Primary
	t.Inverse = p.Inverse
	t.InverseText = p.InverseText
	t.Scrollbar = p.Outline
	t.ScrollbarWidth = 8

	t.Radius = RadiusSM
	// 4 是 MyGo 的默认间距单位：复选框方框 16、输入框内边距 6/10。
	t.Spacing = 4
	t.FontSize = FontBody
	t.TooltipDelay = 500 * time.Millisecond
	return &t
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
