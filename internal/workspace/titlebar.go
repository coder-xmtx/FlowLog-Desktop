package workspace

import (
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleBar 是自绘标题栏：左边是应用标识，中间是三个模式页签，右边是窗口按钮。
//
// 参数 deps 提供窗口动作，mode 是当前模式，onMode 切换模式。
// 整条标题栏可以拖动窗口，双击空白处最大化；页签与窗口按钮自己处理点击。
func TitleBar(deps Deps, current Mode, onMode func(Mode)) ui.Element {
	palette := design.PaletteOf()

	bar := ui.Row().Style(
		s.Height(design.TitleBarHeight),
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Padding(0, 10),
		s.Background(palette.SurfaceContainerLow),
	)

	bar.Children(func() {
		// 左：应用图标与名字。点击回到记录模式的概览页。
		brand := ui.Row().Style(
			s.Height(s.Fill), s.Align(s.Center), s.Gap(8),
			s.Padding(0, 6), s.Radius(design.RadiusXS),
			s.Cursor(s.CursorPointer),
			design.HoverLayer(palette.OnSurface),
		).DragWindow()
		brand.Children(func() {
			ui.Icon(icon.IconSVG).Style(
				s.Width(22), s.Height(22),
				s.TextColor(palette.Primary), s.NoShrink(true),
			)
			ui.Text(locales.AppName()).Style(
				s.FontSize(design.FontSmall), s.FontWeight(600),
				s.TextColor(palette.Primary), s.SingleLine(true),
			)
		})
		brand.OnClick(func() { onMode(ModeRecords) })

		dragLeft := ui.Box().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()

		ui.Row().Style(s.Gap(4), s.NoShrink(true)).Children(func() {
			components.ModeTab(components.ModeTabProps{
				Key: "mode-records", Icon: icon.Records, Label: locales.ModeRecords(),
				Active: current == ModeRecords, OnClick: func() { onMode(ModeRecords) },
			})
			components.ModeTab(components.ModeTabProps{
				Key: "mode-documents", Icon: icon.Documents, Label: locales.ModeDocuments(),
				Active: current == ModeDocuments, OnClick: func() { onMode(ModeDocuments) },
			})
			components.ModeTab(components.ModeTabProps{
				Key: "mode-settings", Icon: icon.Settings, Label: locales.ModeSettings(),
				Active: current == ModeSettings, OnClick: func() { onMode(ModeSettings) },
			})
		})

		dragRight := ui.Box().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()

		ui.Row().Style(s.Gap(2), s.NoShrink(true)).Children(func() {
			windowButton("win-min", locales.CommonMinimize(), icon.Minus, false, deps.MinimizeWindow)
			ui.Dynamic(func() {
				maximizedIcon, maximizeLabel := icon.Square, locales.CommonMaximize()
				if deps.Maximized.Get() {
					maximizedIcon, maximizeLabel = icon.Restore, locales.CommonUnmaximize()
				}
				windowButton("win-max", maximizeLabel, maximizedIcon, false, deps.ToggleMaximizeWindow)
			})
			windowButton("win-close", locales.CommonClose(), icon.Close, true, deps.CloseWindow)
		})

		_ = dragLeft
		_ = dragRight
	})

	return bar
}

// windowButton 是标题栏右上角的窗口按钮（最小化、最大化、关闭）。
//
// 参数 key 是稳定身份，label 是无障碍名称与提示，svg 是图标，
// danger 为真时悬停变成错误色的关闭样式，onClick 是点击动作。
func windowButton(key any, label string, svg *ui.SVG, danger bool, onClick func()) ui.Element {
	palette := design.PaletteOf()
	hoverBackground := palette.OnSurface.Alpha(0.08)
	hoverForeground := palette.OnSurface
	if danger {
		hoverBackground = palette.Error
		hoverForeground = palette.OnError
	}

	button := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(40), s.Height(32), s.Radius(design.RadiusXS),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent),
		s.TextColor(palette.OnSurfaceVariant),
		s.Hover(s.Background(hoverBackground), s.TextColor(hoverForeground)),
		s.Pressed(s.Background(hoverBackground)),
	)
	button.Children(func() {
		ui.Icon(svg).Style(s.Width(15), s.Height(15))
	})
	return button.OnClick(onClick)
}
