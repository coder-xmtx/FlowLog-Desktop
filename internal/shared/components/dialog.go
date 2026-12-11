package components

import (
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dialog 是 Material 3 的居中弹窗：半透明遮罩加面板，淡入并轻微放大。
//
// 参数 open 控制显示；body 在面板里构建内容。点遮罩或按 Esc 会把 open
// 设为 false。适合确认框、引导这类小内容。
func Dialog(open *ui.Signal[bool], body func()) {
	palette := design.PaletteOf()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(6, 10, 28, 0.46)))
		panel.Style(
			s.Padding(24), s.Gap(18), s.Radius(design.RadiusLG),
			s.MaxWidth(720),
			s.Background(palette.SurfaceContainerHigh),
			s.Shadow(s.BoxShadow{Y: 24, Blur: 48, Color: s.RGBA(6, 10, 28, 0.28)}),
			ui.Animate(&ui.Transition{Animation: ui.Snappy}),
			s.Enter(s.Opacity(0), s.Scale(0.97), s.Y(8)),
			s.Exit(s.Opacity(0), s.Scale(0.97)),
		)
		panel.Children(body)
	})
}

// Sheet 是从窗口底部滑入的大弹窗，用于学记、随笔这类较长的编辑表单。
//
// 参数 open 控制显示；body 在面板里构建内容。面板宽度随窗口变化（560–760
// DIP），高度不超过窗口的 88%，内容超出的部分由调用方放进 ScrollView。
// 点遮罩或按 Esc 会关闭。
func Sheet(open *ui.Signal[bool], body func()) {
	palette := design.PaletteOf()
	windowSize := ui.Current().Size()

	width := func() float32 {
		width := windowSize.Get().Width * 0.82
		if width < 560 {
			return 560
		}
		if width > 760 {
			return 760
		}
		return width
	}
	maxHeight := func() s.Length {
		height := windowSize.Get().Height * 0.88
		if height < 320 {
			height = 320
		}
		return s.Px(height)
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Background(s.RGBA(6, 10, 28, 0.46)),
			s.Justify(s.End),
		)
		panel.Style(
			s.Width(func() s.Length { return s.Px(width()) }),
			s.MaxHeight(maxHeight),
			s.Margin(0, 0, 0, 0),
			s.Padding(24, 26, 22),
			s.Gap(16),
			// 只有上沿是圆角，像从底部抽出的一张纸。
			s.Radius(design.RadiusLG, design.RadiusLG, 0, 0),
			s.Background(palette.SurfaceContainerHigh),
			s.Shadow(s.BoxShadow{Y: -12, Blur: 40, Color: s.RGBA(6, 10, 28, 0.32)}),
			ui.Animate(&ui.Transition{Animation: ui.Smooth}),
			s.Enter(s.Y(48), s.Opacity(0)),
			s.Exit(s.Y(48), s.Opacity(0)),
		)
		panel.Children(body)
	})
}

// SheetHeader 是底部弹窗的标题行：标题、保存快捷键提示与关闭按钮。
//
// 参数 title 是标题，shortcut 是“⚡ + Enter 保存”这类提示（可为空），
// onClose 是关闭按钮的动作。
func SheetHeader(title, shortcut string, onClose func()) ui.Element {
	palette := design.PaletteOf()
	return ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(
			s.FontSize(design.FontHeading), s.FontWeight(600),
			s.TextColor(palette.OnSurface), s.SingleLine(true), s.Grow(1),
		)
		if shortcut != "" {
			ui.Text(shortcut).Style(
				s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
			)
		}
		IconButton("close-dialog", locales.CommonClose(), icon.Close, onClose)
	})
}
