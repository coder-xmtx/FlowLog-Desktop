package journal

import (
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// editorSheet 是随笔编辑器：从窗口底部滑入的弹层，打开时重新载入当前草稿。
//
// 参数 service 是随笔服务，弹层绑定它的编辑器信号，保存与删除都调用它的方法。
func editorSheet(service *Service) {
	editor := service.Editor()
	components.Sheet(editor.Open, func() {
		editorBody(service)
	})
}

// editorBody 构建编辑器里的内容。
//
// 弹层每次打开都会重新构建，所以标题、删除按钮这些「打开时才知道」的东西
// 可以直接读当时的草稿状态。参数 service 是随笔服务。
func editorBody(service *Service) {
	palette := design.PaletteOf()
	editor := service.Editor()
	editing := editor.ID != ""
	windowSize := ui.Current().Size()

	editorHeader(service, editing)

	ui.Column().Style(s.Width(168)).Children(func() {
		components.Field(locales.FieldDate(), func() {
			ui.DateInput(editor.Date).
				Key("journal-date").
				Label(locales.FieldDate())
		}, "")
	})

	components.Field(locales.FieldContent(), func() {
		ui.TextArea(editor.Content).
			Lines(8, 16).
			Placeholder(locales.JournalWriteHint()).
			Key("journal-text").
			Label(locales.FieldContent()).
			Style(
				s.MinHeight(0), s.Width(s.Fill),
				// 文本域最多长到窗口的三分之一左右：弹层高度有上限，
				// 再高会把底部的保存按钮挤出屏幕；超出的正文由文本域自己滚动。
				s.MaxHeight(func() s.Length {
					return s.Px(windowSize.Get().Height * 0.34)
				}),
			)
	}, "")

	ui.Show(func() bool { return editor.Err.Get() != "" }, func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Icon(icon.Alert).Style(
				s.Width(design.FontSmall*design.IconTextSizeRatio),
				s.Height(design.FontSmall*design.IconTextSizeRatio),
				s.TextColor(palette.Error),
				s.Y(design.IconOpticalShift(design.FontSmall)),
				s.NoShrink(true),
			)
			ui.Text(editor.Err).Style(
				s.FontSize(design.FontSmall), s.TextColor(palette.Error),
				s.Grow(1), s.LineHeight(1.4),
			)
		})
	})

	components.Divider()

	editorActions(service, editing)

	ui.Shortcut(ui.Cmd, ui.KeyEnter, service.SaveEditor)
}

// editorHeader 构建弹层标题行：标题、保存快捷键提示与关闭按钮。
//
// 参数 service 是随笔服务，editing 表示正在改已有随笔（否则是新增）。
func editorHeader(service *Service, editing bool) {
	palette := design.PaletteOf()
	editor := service.Editor()

	title := locales.JournalWrite()
	if editing {
		title = locales.JournalEdit()
	}

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(
			s.FontSize(design.FontHeading), s.FontWeight(600),
			s.TextColor(palette.OnSurface), s.SingleLine(true), s.Grow(1),
		)
		ui.Text(platform.CmdName()+locales.CommonSaveShortcut()).Style(
			s.FontSize(design.FontTiny), s.SingleLine(true),
			s.TextColor(palette.OnSurfaceVariant),
		)
		components.IconButton("close-journal", locales.CommonCloseEditor(), icon.Close, func() {
			editor.Open.Set(false)
		})
	})
}

// editorActions 构建弹层底部的按钮行：编辑时左侧可删除，右侧取消与保存。
//
// 参数 service 是随笔服务，editing 表示正在改已有随笔（否则是新增）。
func editorActions(service *Service, editing bool) {
	editor := service.Editor()

	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		if editing {
			components.DangerTextButton("delete-journal", locales.CommonDeleteThis(), func() {
				id := editor.ID
				editor.Open.Set(false)
				service.AskDelete(id)
			})
		}
		ui.Spacer()
		components.TextButton("cancel-journal", locales.CommonCancel(), func() {
			editor.Open.Set(false)
		})
		components.FilledButton("save-journal", locales.CommonSave(), nil, service.SaveEditor)
	})
}
