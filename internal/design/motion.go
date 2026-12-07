package design

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 动效时长参照 Material 3 的 motion tokens：状态变化 150ms，按下 90ms，
// 页面切换 220ms。全部走 ease-out，进入时快、停下时慢，观感更轻。
var (
	// MotionState 是 hover / 聚焦 / 选中这类「原地」状态变化。
	MotionState = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
	// MotionPress 是按下的反馈，比 hover 更快。
	MotionPress = ui.Animation{Duration: 90 * time.Millisecond, Ease: ui.EaseOut}
	// MotionSwitch 是页面、弹层切换。
	MotionSwitch = ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseInOut}
)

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

// PressLayer 是按下时的 state layer，比 hover 深一点。
func PressLayer(tint s.Color) s.Attr {
	return s.Pressed(s.Background(tint.Alpha(0.12)))
}

// Fade 把颜色按 t（0–1）插值，用于自己算的过渡。
func Fade(from, to s.Color, t float32) s.Color {
	return from.Mix(to, t)
}
