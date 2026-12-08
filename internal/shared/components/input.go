package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 勾选框的尺寸常量，用来把它和旁边的文字对齐。
const (
	// checkboxSize 是 MyGo 勾选框方框的边长（主题 Space(4)）。
	checkboxSize = 16
	// checkboxNudge 是勾选框的光学微调：中文的墨迹中心比行盒中心低约 1 DIP。
	checkboxNudge = 1
	// pointCheckboxOffset 是要点行里勾选框的下移量，让方框居中于第一行文字。
	pointCheckboxOffset = (design.FontBody*1.45 - checkboxSize) / 2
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
