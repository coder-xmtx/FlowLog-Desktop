package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Field 是表单里的一组“标签 + 控件 + 可选提示”。
//
// 参数 label 是字段名，content 构建控件（输入框、文本域等），
// hint 是控件下方的浅色说明（可为空）。
func Field(label string, content func(), hint string) ui.Element {
	palette := design.PaletteOf()
	return ui.Column().Style(s.Gap(6), s.MinWidth(0)).Children(func() {
		ui.Field(label, content)
		if hint != "" {
			ui.Text(hint).Style(
				s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
				s.LineHeight(1.5),
			)
		}
	})
}

// Checkbox 构建一个与右侧文字视觉对齐的勾选框。
//
// 参数 key 是它的稳定身份，checked 绑定状态，label 是给读屏与自动化用、
// 界面上不显示的文字。方框下移 1 DIP：中文字形的视觉中心比行盒中心略低。
func Checkbox(key any, checked *ui.Signal[bool], label string) ui.Element {
	return ui.Checkbox(checked, "").Key(key).Label(label).
		Style(s.Y(design.CheckboxOpticalShift))
}

// CheckboxRow 是“勾选框 + 可换行文字”的一行，用于学记要点这类多行内容。
//
// 参数 key 是勾选框的稳定身份，checked 绑定状态，accessibleLabel 是读屏
// 读到的文字，content 构建右侧内容（通常是可换行的文本）。
// 勾选框与内容第一行的视觉中间对齐：按内容行高算出一个上边距，而不是
// 让两者垂直居中（多行内容居中会让勾选框落到中间行）。
func CheckboxRow(key any, checked *ui.Signal[bool], accessibleLabel string, content func()) ui.Element {
	lineHeight := design.FontBody * 1.5
	topOffset := (lineHeight - 16) / 2
	return ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
		ui.Checkbox(checked, "").Key(key).Label(accessibleLabel).Style(
			s.Margin(topOffset+design.CheckboxOpticalShift, 0, 0, 0),
			s.NoShrink(true),
		)
		content()
	})
}

// DialogActions 是弹窗底部的按钮行：左侧可选的危险动作，右侧取消与确认。
//
// 参数 dangerLabel 与 onDanger 是左侧危险动作（空字符串表示不显示），
// cancelLabel 与 onCancel 是取消按钮，confirmLabel 与 onConfirm 是确认按钮。
func DialogActions(
	dangerLabel string,
	onDanger func(),
	cancelLabel string,
	onCancel func(),
	confirmLabel string,
	onConfirm func(),
) ui.Element {
	return ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		if dangerLabel != "" && onDanger != nil {
			DangerTextButton("dialog-danger", dangerLabel, onDanger)
		}
		ui.Spacer()
		if cancelLabel != "" {
			TextButton("dialog-cancel", cancelLabel, onCancel)
		}
		FilledButton("dialog-confirm", confirmLabel, nil, onConfirm)
	})
}
