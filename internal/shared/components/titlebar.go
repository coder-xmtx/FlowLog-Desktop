package components

import (
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// titleBarHeight 标题栏高度
const TitleBarHeight float32 = 38

// TitleBar 标题栏
func TitleBar(
	maximized *ui.Signal[bool],
	onMinimize func(),
	onToggleMaximize func(),
	onClose func(),
) ui.Element {
	p := design.PaletteOf()

	bar := ui.Row().Style(
		s.Height(TitleBarHeight),
		s.Align(s.Center),
		s.Padding(0, 8),
		s.Background(p.SurfaceContainerLow),
	)

	bar.Children(func() {
		handle := ui.Row().Style(
			s.Grow(1),
			s.Height(s.Fill),
			s.Align(s.Center),
		).DragWindow() // DragWindow 双击空白处最大化

		handle.Children(func() {
			Clock() // 调用提取出来的时钟组件
		})

		windowButton("win-min", locales.CommonMinimize(), icon.Minus, false, onMinimize)

		iconNow := func() *ui.SVG {
			if maximized.Get() {
				return icon.Restore
			}
			return icon.Square
		}
		tip := func() string {
			if maximized.Get() {
				return locales.CommonUnmaximize()
			}
			return locales.CommonMaximize()
		}

		windowButtonDynamic("win-max", tip, iconNow, false, onToggleMaximize)

		windowButton("win-close", locales.CommonClose(), icon.Close, true, onClose)
	})
	return bar
}

// windowButton 是标题栏上的一个窗口按钮
//
// 参数 danger 为真时用错误色（关闭按钮），悬停是红色底
func windowButton(key any, label string, icon *ui.SVG, danger bool, on func()) {
	windowButtonDynamic(key, func() string { return label }, func() *ui.SVG { return icon }, danger, on)
}

// windowButtonDynamic 是标签与图标都会变的窗口按钮（最大化 / 还原）
func windowButtonDynamic(key any, label func() string, icon func() *ui.SVG, danger bool, on func()) {
	p := design.PaletteOf()

	hoverBg := p.OnSurface.Alpha(0.08)
	hoverFg := p.OnSurface
	if danger {
		hoverBg = p.Error
		hoverFg = p.OnError
	}

	fg := p.OnSurfaceVariant

	b := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(40), s.Height(30),
		s.Radius(design.RadiusXS),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.TextColor(fg), // 按钮的默认前景色
		s.Hover(
			s.Background(hoverBg),
			s.TextColor(hoverFg), // 悬停整块按钮时改前景色
		),
	)

	b.Children(func() {
		ui.Icon(icon).Style(
			s.FontSize(design.FontLead),
		)
	})

	b.OnClick(on)
}
