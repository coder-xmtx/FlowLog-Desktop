package components

import (
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// titleBarHeight 标题栏高度
const TitleBarHeight float32 = 40

// TitleBar 标题栏
func TitleBar(
	maximized *ui.Signal[bool],
	onMinimize func(),
	onToggleMaximize func(),
	onClose func(),
) ui.Element {
	// 色版
	p := design.PaletteOf()

	// 父容器
	bar := ui.Row().Style(
		s.Height(TitleBarHeight),
		s.Align(s.Center),
		s.Padding(0, 8),
		s.Background(p.SurfaceContainerLow),
	)

	bar.Children(func() {

		// 最左栏
		handle := ui.Row().Style(
			s.Grow(1),
			s.Height(s.Fill),
			s.Align(s.Center),
			s.Gap(10),
		).DragWindow() // DragWindow 双击空白处最大化

		handle.Children(func() {
			// App 图标
			ui.Icon(icon.IconSVG).Style(
				s.FontSize(20),
				s.TextColor(p.Primary),
				s.MarginLeft(10),
			)

			ui.Text("流记 · FLOWLOG").Style(
				s.FontSize(design.FontBody),
				s.TextColor(p.Primary),
				s.FontWeight(s.Bold),
			)

			// 时钟显示组件
			Clock()
		})

		// 最小化按钮
		staticWindowButton("win-min", locales.CommonMinimize(), icon.Minus, false, onMinimize)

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

		// 最大化按钮
		dynamicWindowButton("win-max", tip, iconNow, false, onToggleMaximize)

		// 关闭按钮
		staticWindowButton("win-close", locales.CommonClose(), icon.Close, true, onClose)
	})
	return bar
}

// dynamicWindowButton 动态窗口按钮，支持动态改变标签和图标
func dynamicWindowButton(
	key any, // 标识
	label func() string, // 动态标签
	icon func() *ui.SVG, // 动态图标
	danger bool, // 红色（关闭按钮专用）
	on func(), // 点击事件
) {
	// 色板
	p := design.PaletteOf()
	hoverBg := p.OnSurface.Alpha(0.08)
	hoverFg := p.OnSurface
	if danger {
		hoverBg = p.Error
		hoverFg = p.OnError
	}
	fg := p.OnSurfaceVariant

	// 按钮基础样式
	b := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(40), s.Height(30),
		s.Radius(design.RadiusXS),
		s.Align(s.Center), s.Justify(s.Center),
		s.NoShrink(true),
		s.TextColor(fg),
		s.Hover(
			s.Background(hoverBg),
			s.TextColor(hoverFg),
		),
	)

	// 按钮图标
	b.Children(func() {
		ui.Icon(icon()).Style(s.FontSize(design.FontLead))
	})

	// 点击事件
	b.OnClick(on)
}

// staticWindowButton 静态窗口按钮，不支持动态改变标签和图标
//
// 底层为 dynamicWindowButton
func staticWindowButton(
	key any, // 标识
	label string, // 标签
	icon *ui.SVG, // 图标
	danger bool, // 红色（关闭按钮专用）
	on func(), // 点击事件
) {
	dynamicWindowButton(
		key,
		func() string { return label },
		func() *ui.SVG { return icon },
		danger,
		on,
	)
}
