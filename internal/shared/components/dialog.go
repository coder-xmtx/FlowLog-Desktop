package components

import (
	"flowlog-desktop/internal/shared/design"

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
