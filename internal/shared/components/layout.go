package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageHeader 是页面顶部的标题区：左边标题与副标题，右边操作。
//
// 参数 title 是页面名，subtitle 返回一行说明（可为空字符串），
// actions 构建右侧操作（可为 nil）。窗口较窄时自动改成上下两行，
// 标题不会被挤没。
func PageHeader(title string, subtitle func() string, actions func()) ui.Element {
	palette := design.PaletteOf()
	size := ui.Current().Size()
	stacked := func() bool { return size.Get().Width < 1100 }

	titleBlock := func() {
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(design.FontTitle), s.FontWeight(600), s.LetterSpacing(-0.3),
				s.SingleLine(true), s.TextColor(palette.OnSurface),
			)
			ui.Show(func() bool { return subtitle() != "" }, func() {
				ui.Text(subtitle).Style(
					s.FontSize(design.FontBody), s.TextColor(palette.OnSurfaceVariant),
					s.SingleLine(true),
				)
			})
		})
	}

	header := ui.Column()
	header.Children(func() {
		if actions == nil {
			ui.Row().Style(s.Align(s.Center), s.Padding(26, 32, 18)).Children(titleBlock)
			return
		}
		ui.Show(stacked, func() {
			ui.Column().Style(s.Gap(12), s.Padding(22, 28, 14)).Children(func() {
				ui.Row().Children(titleBlock)
				ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(actions)
			})
		}, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(26, 32, 18)).Children(func() {
				titleBlock()
				actions()
			})
		})
	})
	return header
}

// EmptyState 是空列表时的引导：图标、标题、说明和一颗按钮。
//
// 参数 svg 是顶部图标，title 与 description 是两行说明，action 是按钮文字
// （空字符串表示不显示按钮），onAction 是按钮动作（可为 nil）。
func EmptyState(svg *ui.SVG, title, description, action string, onAction func()) ui.Element {
	palette := design.PaletteOf()
	return ui.Column().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Padding(24, 16), s.Gap(12),
	).Children(func() {
		ui.Box().Style(
			s.Width(60), s.Height(60), s.Radius(30),
			s.Background(palette.SurfaceContainerHigh),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.Icon(svg).Style(
				s.Width(26), s.Height(26), s.TextColor(palette.OnSurfaceVariant),
			)
		})
		ui.Text(title).Style(
			s.FontSize(design.FontLead), s.FontWeight(600),
			s.TextColor(palette.OnSurface), s.TextAlign(s.Center),
		)
		if description != "" {
			ui.Text(description).Style(
				s.FontSize(design.FontBody), s.TextColor(palette.OnSurfaceVariant),
				s.TextAlign(s.Center), s.MaxWidth(420), s.LineHeight(design.BodyLineHeight),
			)
		}
		if action != "" && onAction != nil {
			TonalButton("empty-action", action, nil, onAction)
		}
	})
}

// KVRow 是设置页里的一行：左边固定宽度的标签，右边内容。
//
// 参数 label 是短标签，value 构建右侧内容。
func KVRow(label string, value func()) ui.Element {
	palette := design.PaletteOf()
	return ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(6, 0)).Children(func() {
		ui.Text(label).Style(
			s.FontSize(design.FontSmall), s.TextColor(palette.OnSurfaceVariant),
			s.Width(110), s.NoShrink(true),
		)
		value()
	})
}

// Subtitle 是页面里的一段说明文字（次要色、可换行）。
//
// 参数 text 是说明内容。
func Subtitle(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(design.FontCaption), s.TextColor(design.PaletteOf().OnSurfaceVariant),
		s.LineHeight(1.55),
	)
}
