// Package design 是流记的界面设计系统：颜色板、主题、字号、圆角与间距。
//
// 它只认识样式，不认识业务：页面从这里取颜色与尺寸，组件在这里统一定义
// Material Design 3 的观感。字号、圆角、控件高度这类数字只能从这里取，
// 不在页面里写裸数字，避免界面越来越散。
package design

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 字号阶梯（Material 3 的 type scale，按桌面端需要裁剪成几档）。
//
// 层次来自“字号 + 字重”：大标题 34/600，页面标题 28/600，区块标题 17/600，
// 正文 15/400，说明 13/400，极小号 12/500。
const (
	// FontDisplay 是概览页的问候语。
	FontDisplay float32 = 31
	// FontTitle 是页面标题。
	FontTitle float32 = 25
	// FontHero 是寄语、统计数字。
	FontHero float32 = 23
	// FontHeading 是弹窗标题、导航图标字号。
	FontHeading float32 = 19
	// FontLead 是区块标题、空状态标题。
	FontLead float32 = 16
	// FontBody 是正文：要点、待办、备注。
	FontBody float32 = 14
	// FontSmall 是次要正文：科目、日期、设置项的值。
	FontSmall float32 = 13
	// FontCaption 是说明文字、徽标、按钮里的小字。
	FontCaption float32 = 12
	// FontTiny 是极小号：日历、版本号、字段提示。
	FontTiny float32 = 11
)

// BodyLineHeight 是正文的行高倍数：中文在 1.6 左右读起来最舒服。
const BodyLineHeight float32 = 1.6

// 圆角阶梯（Material 3 的 shape scale）。
const (
	// RadiusXS 是芯片、小标签。
	RadiusXS float32 = 8
	// RadiusSM 是输入框、图标按钮、列表行。
	RadiusSM float32 = 12
	// RadiusMD 是卡片。
	RadiusMD float32 = 20
	// RadiusLG 是弹窗、大的图片容器。
	RadiusLG float32 = 28
	// RadiusFull 是胶囊形按钮。
	RadiusFull float32 = 999
)

// 控件尺寸。
const (
	// ControlHeight 是输入框、下拉框与按钮的统一高度。
	ControlHeight float32 = 40
	// ButtonHeight 是胶囊按钮的高度。
	ButtonHeight float32 = 40
	// IconButtonSize 是只有图标的方形按钮边长。
	IconButtonSize float32 = 34
	// NavItemHeight 是侧边栏导航项的高度。
	NavItemHeight float32 = 40
	// ListRowHeight 是列表行（待办、文件）的高度。
	ListRowHeight float32 = 40
	// TitleBarHeight 是自绘标题栏的高度。
	TitleBarHeight float32 = 44
	// SidebarWidthRecords 是记录模式侧边栏宽度。
	SidebarWidthRecords float32 = 236
	// SidebarWidthDocuments 是文稿模式侧边栏宽度。
	SidebarWidthDocuments float32 = 264
	// PageMaxWidth 是设置页等内容区的最大宽度。
	PageMaxWidth float32 = 1120
	// ReadingMaxWidth 是 Markdown 阅读视图的最大正文宽度。
	ReadingMaxWidth float32 = 720
)

// 间距阶梯：4 的倍数，界面里的 gap 与 padding 从这里取。
const (
	// SpaceXS 是 4 DIP。
	SpaceXS float32 = 4
	// SpaceSM 是 8 DIP。
	SpaceSM float32 = 8
	// SpaceMD 是 12 DIP。
	SpaceMD float32 = 12
	// SpaceLG 是 16 DIP。
	SpaceLG float32 = 16
	// SpaceXL 是 24 DIP。
	SpaceXL float32 = 24
	// SpaceXXL 是 32 DIP。
	SpaceXXL float32 = 32
)

// 动效时长：只给必要的过渡用（弹窗、提示），不给列表悬停加动画。
const (
	// MotionFast 是提示、状态切换的时长。
	MotionFast = 140 * time.Millisecond
	// MotionNormal 是弹窗、面板进出的时长。
	MotionNormal = 220 * time.Millisecond
)

// IconTextSizeRatio 是行内图标相对文字字号的比例。
//
// 图标按 1em 绘制，视觉上略小于文字才协调；1.15 让 15 号正文旁的图标
// 约 17 DIP 高，既清楚又不会顶到行距。
const IconTextSizeRatio float32 = 1.15

// IconTextOpticalShift 是行内图标向下移动的比例（相对文字字号）。
//
// 文字的行盒里，字形墨迹并不在盒子正中：中文字形的视觉中心比行盒中心
// 低约 0.07em；而 ui.Icon 的墨迹在自己的盒子里是居中的。所以把图标整体
// 下移 0.07em，图标与文字的视觉中心才对得齐。这就是“设置了 s.Align(s.Center)
// 却看着没对齐”的原因：Align 对齐的是行盒，不是墨迹。这个比例经过截图
// 像素测量标定，改字号或字体后需要重新检查。
const IconTextOpticalShift float32 = 0.07

// IconOpticalShift 返回某个文字字号下行内图标需要下移的 DIP 数。
//
// 参数 fontSize 是图标旁边文字的字号。
func IconOpticalShift(fontSize float32) float32 {
	return fontSize * IconTextOpticalShift
}

// CheckboxOpticalShift 是勾选框相对文字的垂直微调（DIP）。
const CheckboxOpticalShift float32 = 1

// Theme 把颜色板组装成 MyGo 的主题。
//
// MyGo 每帧都会用“跟随系统 + 桌面偏好”的默认主题重建上下文，所以调用方
// 每帧从 LightTheme/DarkTheme 出发，先套 WithPreferences（对比度、字号缩放、
// 减少动效），再用这里的角色覆盖色板。
//
// 参数 palette 是颜色板，prefs 是桌面偏好；返回可直接 SetTheme 的主题。
func Theme(palette Palette, prefs ui.Preferences) *ui.Theme {
	base := ui.LightTheme()
	if palette.Dark {
		base = ui.DarkTheme()
	}
	theme := *base.WithPreferences(prefs)

	theme.Background = palette.Background
	// 输入框、普通按钮的底色用高一层的容器，hover/pressed 再深一档。
	theme.Surface = palette.SurfaceContainerHigh
	theme.SurfaceHover = palette.SurfaceContainerHighest
	theme.SurfacePressed = palette.SurfaceContainer
	theme.Border = palette.OutlineVariant
	theme.Text = palette.OnSurface
	theme.TextMuted = palette.OnSurfaceVariant

	theme = *theme.WithAccent(palette.Primary)
	// 主色是浅靛蓝时白字对比度不够；主色文字统一用 OnPrimary。
	theme.AccentText = palette.OnPrimary
	theme.AccentHover = palette.Primary.Mix(palette.OnPrimary, 0.12)
	theme.AccentPressed = palette.Primary.Mix(palette.OnPrimary, 0.22)
	theme.InactiveAccent = palette.SurfaceContainerHighest

	theme.Danger = palette.Error
	theme.Success = palette.Tertiary
	theme.Warning = s.Hex("#B26A00")
	if palette.Dark {
		theme.Warning = s.Hex("#FFB95C")
	}
	theme.Selection = palette.PrimaryContainer
	theme.Focus = palette.Primary
	theme.Inverse = palette.Inverse
	theme.InverseText = palette.InverseText
	theme.Scrollbar = palette.Outline
	theme.ScrollbarWidth = 8

	theme.Radius = RadiusSM
	// 4 是 MyGo 的默认间距单位：复选框方框 16、输入框内边距 6/10。
	theme.Spacing = 4
	theme.FontSize = FontBody
	theme.TooltipDelay = 500 * time.Millisecond
	return &theme
}

// HoverLayer 是 MD3 的 state layer：鼠标悬停时在底色上叠一层低透明度的颜色。
//
// MyGo 1.0 里交互状态是样式属性，所以这里返回一条属性，直接放进 Style 里，
// 由引擎自己判断悬停。注意它替换的是背景本身，而不是在已有背景上再叠一层：
// 用在本来没有底色的元素上（文字按钮、菜单项、列表行）。
//
// 参数 tint 是 state layer 的颜色，通常用 OnSurface 或 Primary。
func HoverLayer(tint s.Color) s.Attr {
	return s.Hover(s.Background(tint.Alpha(0.08)))
}

// PressedLayer 是鼠标按下时的 state layer，比悬停更深一档。
//
// 参数 tint 含义同 HoverLayer。
func PressedLayer(tint s.Color) s.Attr {
	return s.Pressed(s.Background(tint.Alpha(0.12)))
}

// CardSurface 是卡片的底色：浅色是纯白，深色是高一层容器。
func CardSurface() s.Color {
	return s.LightDark(Light().SurfaceContainerLowest, Dark().SurfaceContainer)
}

// CardShadow 是卡片的极淡投影：浅色下浮起来，深色下几乎不可见。
func CardShadow() s.Attr {
	return s.Shadow(
		s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(23, 32, 74, 0.04)},
		s.BoxShadow{Y: 6, Blur: 16, Color: s.RGBA(23, 32, 74, 0.05)},
	)
}

// InsetSurface 是比卡片更浅一层的凹陷容器（备注、路径框）。
func InsetSurface() s.Color {
	return s.LightDark(Light().SurfaceContainer, Dark().SurfaceContainerHigh)
}
