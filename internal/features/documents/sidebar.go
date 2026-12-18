package documents

import (
	"fmt"

	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sidebarPane 返回文稿模式的侧边栏：顶部动作按钮，中间是可滚动的默认文稿
// 目录、仓库与已链接文件，底部一行快捷键说明。
//
// 参数 service 是文稿服务，state 是页面状态（文件树共用它的选中项）。
func sidebarPane(service *Service, state *pageState) ui.Element {
	palette := design.PaletteOf()
	sidebar := ui.Column().Style(
		s.Width(design.SidebarWidthDocuments), s.Height(s.Fill), s.NoShrink(true),
		s.Background(palette.SurfaceContainerLow), s.Padding(10), s.Gap(6),
	)
	sidebar.Children(func() {
		sidebarActions(service)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				defaultRepoSection(service, state)
				vaultSections(service, state)
				linkedFileSections(service)
			})
		})
		ui.Text(locales.DocsEditorHint()).Style(
			s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
			s.Padding(4, 0, 0, 0), s.SingleLine(true),
		)
	})
	return sidebar
}

// sidebarActions 返回侧边栏顶部的动作行：新建文稿、打开文件、添加仓库、刷新。
//
// 参数 service 是文稿服务；按钮的悬停提示同时是无障碍名称。
func sidebarActions(service *Service) ui.Element {
	row := ui.Row().Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true))
	row.Children(func() {
		components.IconButton("docs-new", locales.DocsNewDocument(), icon.FilePlus, service.NewDocument)
		components.IconButton("docs-open-file", locales.DocsOpenFile(), icon.FolderOpen, service.OpenFileDialog)
		components.IconButton("docs-add-vault", locales.DocsAddVault(), icon.FolderPlus, service.OpenVaultDialog)
		components.IconButton("docs-refresh", locales.DocsRefresh(), icon.Refresh, service.RefreshTrees)
	})
	return row
}

// defaultRepoSection 返回“默认文稿”分组：分组标题加默认目录的文件树。
//
// 参数 service 是文稿服务，state 是页面状态。默认目录始终显示（即使为空，
// 空的时候给一行说明）。
func defaultRepoSection(service *Service, state *pageState) ui.Element {
	section := ui.Column().Style(s.Width(s.Fill), s.Gap(2))
	section.Children(func() {
		sectionLabel(icon.Folder, locales.DocsDefaultRepo())
		ui.Show(func() bool {
			root := service.DefaultTree().Get()
			return root == nil || len(root.Children) == 0
		}, func() {
			emptyHint(locales.DocsNoFiles())
		}, func() {
			fileTree(service, state, service.DefaultTree(), locales.DocsDefaultRepo())
		})
	})
	return section
}

// vaultSections 返回“仓库”分组：每个仓库一行标题加一棵文件树。
//
// 参数 service 是文稿服务，state 是页面状态；仓库列表变化时由 ui.For 增删。
func vaultSections(service *Service, state *pageState) ui.Element {
	section := ui.Column().Style(s.Width(s.Fill), s.Gap(2))
	section.Children(func() {
		sectionLabel(icon.Vault, locales.DocsVaults())
		ui.Show(func() bool {
			return len(service.Vaults().Get()) == 0
		}, func() {
			emptyHint(locales.DocsNoVaults())
		})
		ui.For(service.Vaults(), func(vault Vault) string {
			return vault.ID
		}, func(vault Vault) {
			vaultBlock(service, state, vault)
		})
	})
	return section
}

// vaultBlock 返回一个仓库：标题行（悬停出现移除按钮）加它的文件树。
//
// 参数 service 是文稿服务，state 是页面状态，vault 是要显示的仓库。
func vaultBlock(service *Service, state *pageState, vault Vault) ui.Element {
	palette := design.PaletteOf()
	block := ui.Column().Style(s.Width(s.Fill), s.Gap(2))
	block.Children(func() {
		header := ui.Row().Style(
			s.Width(s.Fill), s.Height(design.IconButtonSize), s.Padding(0, 6),
			s.Gap(6), s.Align(s.Center), s.Radius(design.RadiusXS),
			design.HoverLayer(palette.OnSurface),
		).Group()
		header.Children(func() {
			rowIcon(icon.Folder, func() s.Color { return palette.OnSurfaceVariant }, design.FontCaption)
			ui.Text(vault.Name).Style(
				s.FontSize(design.FontCaption), s.FontWeight(600),
				s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true), s.Grow(1),
			)
			hoverActions(func() {
				components.IconButton(
					fmt.Sprintf("docs-remove-vault-%s", vault.ID),
					locales.CommonRemove(),
					icon.Trash,
					func() { service.RemoveVault(vault.ID) },
				)
			})
		})
		fileTree(service, state, service.VaultTree(vault.ID), vault.Name)
	})
	return block
}

// linkedFileSections 返回“已链接文件”分组：外部文件列表，点击打开。
//
// 参数 service 是文稿服务；链接列表变化时由 ui.For 增删行。
func linkedFileSections(service *Service) ui.Element {
	section := ui.Column().Style(s.Width(s.Fill), s.Gap(2))
	section.Children(func() {
		sectionLabel(icon.Link, locales.DocsLinkedFiles())
		ui.Show(func() bool {
			return len(service.Links().Get()) == 0
		}, func() {
			emptyHint(locales.DocsNoLinked())
		})
		ui.For(service.Links(), func(link LinkedFile) string {
			return link.ID
		}, func(link LinkedFile) {
			linkedFileRow(service, link)
		})
	})
	return section
}

// linkedFileRow 返回一个已链接文件：图标、文件名，悬停出现“在文件夹显示”
// 与“取消链接”两个按钮。
//
// 参数 service 是文稿服务，link 是要显示的那条链接。
func linkedFileRow(service *Service, link LinkedFile) ui.Element {
	palette := design.PaletteOf()
	name := DocumentName(link.Path)
	row := ui.ButtonBase().
		Key("docs-link-row-"+link.ID).
		Label(name).
		Tooltip(link.Path).
		Style(
			s.Width(s.Fill), s.Height(design.IconButtonSize), s.Padding(0, 6),
			s.Gap(6), s.Align(s.Center), s.Radius(design.RadiusXS),
			design.HoverLayer(palette.OnSurface),
		).
		Group()
	row.OnClick(func() { service.OpenPath(link.Path) })
	row.Children(func() {
		rowIcon(icon.FileText, func() s.Color { return palette.OnSurfaceVariant }, design.FontSmall)
		ui.Text(name).Style(
			s.FontSize(design.FontSmall), s.TextColor(palette.OnSurface),
			s.SingleLine(true), s.Grow(1),
		)
		hoverActions(func() {
			components.IconButton(
				"docs-reveal-"+link.ID,
				locales.DocsReveal(),
				icon.ExternalLink,
				func() { service.RevealFile(link.Path) },
			)
			components.IconButton(
				"docs-unlink-"+link.ID,
				locales.DocsUnlink(),
				icon.Close,
				func() { service.Unlink(link.Path) },
			)
		})
	})
	return row
}

// fileTree 返回一棵可展开的文件树：目录在前、文件在后，双击文件打开。
//
// 参数 service 是文稿服务，state 是页面状态（共用选中项），roots 是提供根
// 节点的读取器，label 是这棵树的无障碍名称。文件行在它是当前文稿时用主色。
func fileTree(service *Service, state *pageState, roots ui.Reader[*Node], label string) ui.Element {
	palette := design.PaletteOf()
	// kindByPath 记下每个可见行是不是文件夹：选中文件时用来决定要不要打开。
	isDirByPath := make(map[string]bool)
	// 行文字颜色：选中行用主色容器上的文字色（否则浅色主色字压在浅色容器上
	// 几乎看不清），当前打开但未选中的文件用主色，其余用正文色。
	colorFor := func(path string, row ui.TreeRow) func() s.Color {
		return func() s.Color {
			if row.Selected() {
				return palette.OnPrimaryContainer
			}
			if service.Open().Get().Path == path {
				return palette.Primary
			}
			return palette.OnSurface
		}
	}
	tree := ui.Tree(
		func() []Node {
			root := roots.Get()
			if root == nil {
				return nil
			}
			return root.Children
		},
		func(node Node) string {
			return node.Path
		},
		func(node Node) []Node {
			if !node.IsDir || len(node.Children) == 0 {
				return nil
			}
			return node.Children
		},
		func(node Node, row ui.TreeRow) {
			isDirByPath[node.Path] = node.IsDir
			iconSVG := icon.FileText
			if node.IsDir {
				iconSVG = icon.Folder
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				rowIcon(iconSVG, colorFor(node.Path, row), design.FontSmall)
				ui.Text(node.Name).Style(
					s.FontSize(design.FontSmall), s.SingleLine(true), s.Grow(1),
					s.TextColor(colorFor(node.Path, row)),
				)
			})
		},
	).
		Select(state.selectedPath).
		RowLabel(func(node Node) string { return node.Name }).
		RowHeight(30).
		Indent(14).
		Label(label).
		OnActivate(func(node Node) {
			if node.IsDir {
				return
			}
			service.OpenPath(node.Path)
		})
	// 选中行的配色与悬停底色：选中用主色容器，未选中悬停用淡淡的 state layer。
	// 文件树是单选：选中一个文件（鼠标点击或键盘上下移动）就打开它，
	// 选中文件夹则只选中，不打开。
	ui.Watch(state.selectedPath.Get, func(path string, _ string) {
		if path == "" || service.Open().Peek().Path == path {
			return
		}
		if isDir, ok := isDirByPath[path]; ok && !isDir {
			service.OpenPath(path)
		}
	})

	tree.SelectionColor(palette.PrimaryContainer).SelectionTextColor(palette.OnPrimaryContainer)
	tree.RowStyle(s.Of(
		s.Padding(0, 6), s.Radius(design.RadiusXS),
		s.Hover(s.Background(palette.OnSurface.Alpha(0.06))),
	))
	tree.Style(s.Width(s.Fill))
	return tree.Element
}

// rowIcon 返回一行里的小图标，按旁边的文字字号对齐。
//
// 参数 svg 是图标，color 返回当前颜色（可跟随信号），size 是旁边文字的字号。
func rowIcon(svg *ui.SVG, color func() s.Color, size float32) ui.Element {
	iconSize := size * design.IconTextSizeRatio
	return ui.Icon(svg).Style(
		s.Width(iconSize), s.Height(iconSize),
		s.TextColor(color),
		s.Y(design.IconOpticalShift(size)),
	)
}

// sectionLabel 返回分组标题：小图标加全大写感的小字。
//
// 参数 svg 是标题前的图标，label 是标题文字。
func sectionLabel(svg *ui.SVG, label string) ui.Element {
	palette := design.PaletteOf()
	return ui.Row().Style(
		s.Width(s.Fill), s.Padding(2, 6), s.Gap(6), s.Align(s.Center), s.NoShrink(true),
	).Children(func() {
		rowIcon(svg, func() s.Color { return palette.OnSurfaceVariant }, design.FontCaption)
		ui.Text(label).Style(
			s.FontSize(design.FontCaption), s.FontWeight(600),
			s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true),
		)
	})
}

// emptyHint 返回分组里没有内容时的浅色说明文字。
//
// 参数 label 是说明文字。
func emptyHint(label string) ui.Element {
	palette := design.PaletteOf()
	return ui.Text(label).Style(
		s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
		s.Padding(0, 6), s.LineHeight(1.5),
	)
}

// hoverActions 把悬停才出现的行内操作包起来：容器始终占位，只改透明度，
// 悬停整行（GroupHover）时淡入，不改变任何布局尺寸。
//
// 参数 build 构建里面的图标按钮。
func hoverActions(build func()) ui.Element {
	actions := ui.Row().Style(
		s.Align(s.Center), s.Gap(2), s.NoShrink(true),
		s.Opacity(0), s.GroupHover(s.Opacity(1)),
	)
	actions.Children(build)
	return actions
}
