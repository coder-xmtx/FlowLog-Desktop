package documents

import (
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// renameDialog 是“重命名当前文稿”的小弹窗。
//
// 参数 service 是文稿服务，state 是页面状态（renameOpen / renameDraft 由工具栏
// 打开时写入）。确定后由 service.RenameCurrent 执行改名，成功才关闭弹窗。
func renameDialog(service *Service, state *pageState) {
	palette := design.PaletteOf()
	components.Dialog(state.renameOpen, func() {
		ui.Column().Style(s.Width(400), s.Gap(14)).Children(func() {
			ui.Text(locales.CommonRename()).Style(
				s.FontSize(design.FontHeading), s.FontWeight(600),
				s.TextColor(palette.OnSurface), s.SingleLine(true),
			)
			components.Field(locales.DocsFileName(), func() {
				input := ui.TextInput(state.renameDraft).
					MaxLength(120).
					Placeholder(locales.DocsRenamePlaceholder())
				input.Label(locales.DocsFileName()).Key("docs-rename-input")
				input.OnSubmit(func() {
					if service.RenameCurrent(state.renameDraft.Peek()) {
						state.renameOpen.Set(false)
					}
				})
			}, "")
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Spacer()
				components.TextButton("docs-rename-cancel", locales.CommonCancel(), func() {
					state.renameOpen.Set(false)
				})
				components.FilledButton("docs-rename-confirm", locales.CommonSave(), nil, func() {
					if service.RenameCurrent(state.renameDraft.Peek()) {
						state.renameOpen.Set(false)
					}
				})
			})
		})
	})
}
