package view

import (
	"time"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// titleBarHeight 是自绘标题栏的高度。
const titleBarHeight float32 = 38

// titleBar 是自绘的窗口标题栏：左边是当前时间，整条可以拖动窗口，
// 右上角是最小化 / 最大化 / 关闭。
//
// 窗口用 TitleBarHidden + HideWindowButtons 去掉了系统标题栏与按钮，
// 这条栏补上它们；双击空白处等于最大化（MyGo 的 DragWindow 自带）。
//
// 它由 view.Root 放进 ui.Overlay 里画：弹窗的遮罩在普通层，标题栏在
// 弹层之上，所以开着「写学记」也能拖窗口。
func titleBar(a *app.App) ui.Element {
	p := design.PaletteOf()

	bar := ui.Row().Style(
		s.Height(titleBarHeight), s.Align(s.Center), s.Padding(0, 8),
		s.Background(p.SurfaceContainerLow),
	)

	bar.Children(func() {
		// 拖动手柄：整条减去右侧按钮的部分。
		handle := ui.Row().Style(s.Grow(1), s.Height(s.Fill), s.Align(s.Center)).DragWindow()
		handle.Children(func() {
			clock()
		})

		windowButton("win-min", locales.CommonMinimize(), icon.Minus, false, a.MinimizeWindow)

		icon_now := func() *ui.SVG {
			if a.Maximized.Get() {
				return icon.Restore
			}
			return icon.Square
		}
		tip := func() string {
			if a.Maximized.Get() {
				return locales.CommonUnmaximize()
			}
			return locales.CommonMaximize()
		}
		windowButtonDynamic("win-max", tip, icon_now, false, a.ToggleMaximizeWindow)

		windowButton("win-close", locales.CommonClose(), icon.Close, true, a.CloseWindow)
	})
	return bar
}

// clock 在标题栏左侧显示当前时间（24 小时制），每分钟走一格。
func clock() {
	c := ui.Current()
	now := ui.NewSignal(c.Now())

	var tick func()
	tick = func() {
		// 用窗口自己的时钟算间隔：测试器的时钟是固定的，混用真实时间会立刻
		// 触发下一次，变成死循环。
		at := now.Peek()
		next := at.Truncate(time.Minute).Add(time.Minute)
		c.After(next.Sub(at), func() {
			now.Set(c.Now())
			tick()
		})
	}
	tick()

	p := design.PaletteOf()
	ui.Text(func() string {
		return now.Get().Format("15:04")
	}).Style(
		s.FontSize(design.FontSmall),
		s.TextColor(p.OnSurfaceVariant),
		s.SingleLine(true),
		s.Padding(0, 10, 0),
	)
}

// windowButton 是标题栏上的一个窗口按钮。
//
// 参数 danger 为真时用错误色（关闭按钮），悬停是红色底。
func windowButton(key any, label string, icon *ui.SVG, danger bool, on func()) {
	windowButtonDynamic(key, func() string { return label }, func() *ui.SVG { return icon }, danger, on)
}

// windowButtonDynamic 是标签与图标都会变的窗口按钮（最大化 / 还原）。
func windowButtonDynamic(key any, label func() string, icon func() *ui.SVG, danger bool, on func()) {
	p := design.PaletteOf()

	hoverBg := p.OnSurface.Alpha(0.08)
	hoverFg := p.OnSurface
	if danger {
		hoverBg = p.Error
		hoverFg = p.OnError
	}

	b := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(40), s.Height(30), s.Radius(design.RadiusXS),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Hover(s.Background(hoverBg)),
	)

	fg := p.OnSurfaceVariant
	if danger {
		fg = p.OnSurfaceVariant
	}
	b.Children(func() {
		ui.Icon(icon).Style(s.FontSize(design.FontLead), s.TextColor(fg), s.Hover(s.TextColor(hoverFg)))
	})

	b.OnClick(on)
}
