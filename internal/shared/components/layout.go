package components

import (
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageHeader 是页面顶部的标题区：左边标题与副标题，右边操作。
//
// 参数 title 是页面名，subtitle 是一行说明（可为空），actions 构建右侧操作。
// 窗口窄时（内容区放不下两侧）自动改成上下两行，标题不会被挤没。
func PageHeader(title string, subtitle func() string, actions func()) ui.Element {
	p := design.PaletteOf()
	size := ui.Current().Size()
	stacked := func() bool { return size.Get().Width < 1020 }

	titleBlock := func() {
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(design.FontTitle), s.FontWeight(600), s.LetterSpacing(-0.3),
				s.SingleLine(true), s.TextColor(p.OnSurface))
			ui.Show(func() bool { return subtitle() != "" }, func() {
				ui.Text(subtitle).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.SingleLine(true))
			})
		})
	}

	root := ui.Column()
	root.Children(func() {
		if actions == nil {
			ui.Row().Style(s.Align(s.Center), s.Padding(28, 32, 16)).Children(titleBlock)
			return
		}
		ui.Show(stacked, func() {
			ui.Column().Style(s.Gap(12), s.Padding(24, 28, 14)).Children(func() {
				ui.Row().Children(titleBlock)
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(actions)
			})
		}, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(28, 32, 16)).Children(func() {
				titleBlock()
				actions()
			})
		})
	})
	return root
}

// Divider 是一条 1 DIP 的分隔线，颜色用最弱的描边色。
func Divider() ui.Element {
	return ui.Box().Style(
		s.Height(1),
		s.Background(design.PaletteOf().OutlineVariant),
		s.Margin(2, 0),
	)
}

// EmptyState 是空列表时的引导：图标、说明和一颗按钮。
//
// 参数 icon 是顶部图标，title 与 desc 是两行说明，action 是按钮文字
// （空字符串表示不显示按钮），on 是按钮动作。
func EmptyState(icon *ui.SVG, title, desc, action string, on func()) ui.Element {
	p := design.PaletteOf()
	return ui.Column().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.Padding(12, 16), s.Gap(12),
	).Children(func() {
		ui.Box().Style(
			s.Width(56),
			s.Height(56),
			s.Radius(28),
			s.Background(p.SurfaceContainerHigh),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			ui.Icon(icon).Style(
				s.FontSize(24),
				s.TextColor(p.OnSurfaceVariant),
			)
		})
		ui.Text(title).Style(s.FontSize(design.FontLead), s.FontWeight(600), s.TextColor(p.OnSurface))
		if desc != "" {
			ui.Text(desc).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant),
				s.TextAlign(s.Center), s.MaxWidth(380), s.LineHeight(1.5))
		}
		if action != "" && on != nil {
			TonalButton("empty-action", action, nil, on)
		}
	})
}

// KVRow 是设置页里的一行：左边固定宽度的标签，右边内容。
//
// 参数 label 是短标签，value 构建右侧内容。
func KVRow(label string, value func()) ui.Element {
	p := design.PaletteOf()
	return ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(8, 0)).Children(func() {
		ui.Text(label).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant),
			s.Width(96), s.NoShrink(true))
		value()
	})
}
