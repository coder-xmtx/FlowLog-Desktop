package documents

import (
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
)

// editorPane 返回打开文稿后的编辑区：工具栏、路径/字数状态行与正文。
//
// 参数 service 是文稿服务，state 是页面状态。正文按 service.Preview() 在
// 阅读视图与源码编辑器之间切换，两者共用同一份内容。
func editorPane(service *Service, state *pageState) ui.Element {
	pane := ui.Column().Style(
		s.Grow(1), s.Height(s.Fill), s.Width(s.Fill), s.MinWidth(0),
	)
	pane.Children(func() {
		editorToolbar(service, state)
		editorStatus(service)
		ui.Show(func() bool {
			return service.Preview().Get()
		}, func() {
			previewView(service, state)
		}, func() {
			sourceView(state)
		})
	})
	return pane
}

// editorToolbar 返回文稿工具栏：文件名、修改标记、外部文件标记，右侧是视图
// 切换、保存/另存为、链接、在文件夹中显示与关闭。
//
// 参数 service 是文稿服务，state 是页面状态（分段控件绑定它的 viewIndex）。
func editorToolbar(service *Service, state *pageState) ui.Element {
	palette := design.PaletteOf()
	toolbar := ui.Row().Style(
		s.Width(s.Fill), s.Padding(14, 20, 8, 20), s.Gap(8), s.Align(s.Center),
	)
	toolbar.Children(func() {
		ui.Text(func() string { return service.Open().Get().Name }).Style(
			s.FontSize(design.FontLead), s.FontWeight(600),
			s.TextColor(palette.OnSurface), s.SingleLine(true), s.MaxWidth(420),
		)
		ui.Show(func() bool {
			return service.Open().Get().Dirty
		}, modifiedBadge)
		ui.Show(func() bool {
			return service.Open().Get().External
		}, func() {
			components.Chip(locales.DocsExternal(), components.ToneNeutral).Key("docs-external")
		})
		ui.Spacer()
		viewToggle(state)
		saveButton(service)
		components.OutlinedButton("docs-save-as", locales.DocsSaveAs(), nil, service.SaveAs)
		components.IconButton("docs-rename", locales.CommonRename(), icon.Pen, func() {
			state.renameDraft.Set(service.Open().Peek().Name)
			state.renameOpen.Set(true)
		})
		ui.Show(func() bool {
			return canLinkCurrent(service)
		}, func() {
			components.OutlinedButton("docs-link", locales.DocsLink(), icon.Link, service.LinkCurrent)
		})
		ui.Show(func() bool {
			return isCurrentLinked(service)
		}, func() {
			components.ChipWithIcon(icon.Check, locales.DocsLinked(), components.ToneTertiary).Key("docs-linked")
		})
		components.IconButton("docs-reveal", locales.DocsReveal(), icon.ExternalLink, service.RevealCurrent)
		components.IconButton("docs-close", locales.DocsClose(), icon.Close, service.Close)
	})
	return toolbar
}

// modifiedBadge 返回“已修改”标记：主色小圆点加说明文字。
func modifiedBadge() {
	palette := design.PaletteOf()
	ui.Row().Style(s.Gap(5), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(palette.Primary))
		ui.Text(locales.DocsModified()).Style(
			s.FontSize(design.FontCaption), s.TextColor(palette.Primary), s.SingleLine(true),
		)
	})
}

// editorStatus 返回路径与字数状态行：左侧是文稿绝对路径，右侧是加载状态或
// “N 词 · M 字”。
//
// 参数 service 是文稿服务。
func editorStatus(service *Service) ui.Element {
	palette := design.PaletteOf()
	row := ui.Row().Style(
		s.Width(s.Fill), s.Padding(0, 20, 8, 20), s.Gap(12), s.Align(s.Center),
	)
	row.Children(func() {
		ui.Text(func() string { return service.Open().Get().Path }).Style(
			s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
			s.SingleLine(true), s.Grow(1),
		)
		ui.Show(func() bool {
			return service.Loading().Get()
		}, func() {
			ui.Text(locales.DocsLoading()).Style(
				s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true),
			)
		}, func() {
			ui.Text(func() string {
				words, chars := utils.WordCount(service.Open().Get().Content)
				return locales.DocsCharsAndWords(words, chars)
			}).Style(
				s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true),
			)
		})
	})
	return row
}

// viewToggle 返回阅读/源码分段控件：图标加文字，选中的一段浮起。
//
// 参数 state 是页面状态。分段控件写 state.viewIndex，由 Page 里的 Watch
// 同步到 service.Preview()。
func viewToggle(state *pageState) ui.Element {
	palette := design.PaletteOf()
	parts := ui.SegmentedBase(state.viewIndex)
	track := parts.Group.Key("docs-view-toggle").Style(
		s.Height(36), s.Padding(3), s.Radius(design.RadiusFull), s.Gap(2),
		s.NoShrink(true), s.Background(palette.SurfaceContainerHigh),
	)
	selectedSurface := s.LightDark(design.Light().SurfaceContainerLowest, design.Dark().SurfaceContainerHighest)
	track.Children(func() {
		options := []struct {
			// svg 是这一段的图标。
			svg *ui.SVG
			// label 是这一段的文字。
			label string
		}{
			{svg: icon.Eye, label: locales.DocsPreview()},
			{svg: icon.Code, label: locales.DocsSource()},
		}
		for index, option := range options {
			choiceIndex := index
			selected := func() bool { return state.viewIndex.Get() == choiceIndex }
			segment := parts.Segment()
			segment.Style(
				s.Height(30), s.Padding(0, 12), s.Radius(design.RadiusFull),
				s.Gap(6), s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(palette.Primary.Alpha(0.06))),
				s.Dynamic(func() s.Attr {
					if !selected() {
						return s.Attr{}
					}
					return s.Of(
						s.Background(selectedSurface),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(23, 32, 74, 0.12)}),
					)
				}),
			)
			option := option
			segment.Children(func() {
				foreground := func() s.Color {
					if selected() {
						return palette.OnSurface
					}
					return palette.OnSurfaceVariant
				}
				rowIcon(option.svg, foreground, design.FontCaption)
				ui.Text(option.label).Style(
					s.FontSize(design.FontCaption), s.FontWeight(500),
					s.TextColor(foreground), s.SingleLine(true),
				)
			})
		}
	})
	return track
}

// saveButton 返回保存按钮：没有未保存修改或正在加载时禁用。
//
// 参数 service 是文稿服务；点击后由服务在后台写盘，成功提示与 Dirty 变化
// 再反过来更新界面。
func saveButton(service *Service) ui.Element {
	return components.FilledButton("docs-save", locales.DocsSave(), icon.Save, func() {
		service.Save()
	})
}

// isCurrentLinked 报告当前文稿是否已经在已链接文件列表里。
//
// 参数 service 是文稿服务。读取 Links 信号是为了在链接/取消链接后让调用方
// 的绑定重新计算。
func isCurrentLinked(service *Service) bool {
	service.Links().Get()
	current := service.Open().Get()
	return current.Path != "" && service.IsLinked(current.Path)
}

// canLinkCurrent 报告当前文稿是否可以链接到流记：外部文件且还没链接过。
//
// 参数 service 是文稿服务。
func canLinkCurrent(service *Service) bool {
	current := service.Open().Get()
	return current.Path != "" && current.External && !isCurrentLinked(service)
}

// previewView 返回阅读视图：正文靠左排版、限制最大宽度，随窗口滚动。
//
// 参数 service 是文稿服务，state 是页面状态（复用它的 Markdown 选项）。
func previewView(service *Service, state *pageState) ui.Element {
	scroll := ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill))
	scroll.Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			markdown.View(
				func() string { return service.Open().Get().Content },
				state.markdownOptions,
			).Style(
				s.Padding(28, 44), s.MaxWidth(design.ReadingMaxWidth), s.Width(s.Fill),
			)
		})
	})
	return scroll
}

// sourceView 返回源码视图：挂载编辑器、记下焦点入口，并在显示时聚焦。
//
// 参数 state 是页面状态。切换文稿时 Page 里的 Watch 会通过 focusSource 把
// 焦点送回来，所以从文件树打开文稿后可以直接输入。
func sourceView(state *pageState) ui.Element {
	view := editor.View(state.editorState).Style(
		s.Grow(1), s.Width(s.Fill), s.Padding(8),
	)
	state.focusSource = func() { view.Focus() }
	ui.OnCleanup(func() { state.focusSource = nil })
	view.Focus()
	return view
}
