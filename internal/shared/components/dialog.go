package components

import (
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dialog 是 Material 3 的弹窗：半透明遮罩 + 高一层容器色的面板 + 28 圆角。
//
// 参数 open 控制显示，body 在面板里构建内容。点遮罩或按 Esc 会把它设为 false。
func Dialog(open *ui.Signal[bool], body func()) {
	p := design.PaletteOf()
	ui.DialogBase(open, func(back, panel ui.Element) {
		back.Style(s.Background(s.RGBA(6, 10, 28, 0.42)))
		panel.Style(
			s.Padding(24), s.Gap(18), s.Radius(design.RadiusLG),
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
	p := design.PaletteOf()
	Dialog(open, func() {
		ui.Text(title).Style(s.FontSize(design.FontHeading), s.FontWeight(600), s.TextColor(p.OnSurface))
		ui.Text(message).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.55))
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
