package studylog

import (
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditorSheet 构建并挂载「写学记」底部弹窗。
//
// 参数 service 是学记服务；弹窗的开关、草稿、日期与校验错误都来自
// service.Editor()。学记页在内容最后调用它一次，弹窗浮在整页之上；
// 弹窗每次打开时重建表单，草稿本身保存在服务里，不会丢。
func EditorSheet(service *Service) {
	editor := service.Editor()
	windowSize := ui.Current().Size()

	components.Sheet(editor.Open, func() {
		palette := design.PaletteOf()
		editing := editor.EntryID != ""
		date := editor.Date.Peek().Format(utils.DateLayout)
		title := editorTitle(editing, date)

		// 表单区高度跟着窗口走：窗口矮时表单自己滚动，按钮始终留在底部。
		formHeight := func() s.Length {
			height := windowSize.Get().Height * 0.5
			if height < 180 {
				height = 180
			}
			return s.Px(height)
		}

		// 标题行：标题、保存快捷键提示与关闭按钮。
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(
				s.FontSize(design.FontHeading), s.FontWeight(600),
				s.TextColor(palette.OnSurface), s.SingleLine(true), s.Grow(1),
			)
			ui.Text(platform.CmdName()+locales.CommonSaveShortcut()).Style(
				s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
			)
			components.IconButton("close-editor", locales.CommonClose(), icon.Close, func() {
				editor.Open.Set(false)
			})
		})

		// 表单：新建时日期可改，编辑已有记录时只读显示日期（与旧版一致）。
		ui.ScrollView().Scrollbars(false).Style(s.MaxHeight(formHeight)).Children(func() {
			ui.Column().Style(s.Gap(14)).Children(func() {
				editorDateRow(editor, service, editing, date)
				editorChapterRow(editor)
				components.Field(locales.FieldPoints(), func() {
					ui.TextArea(editor.Points).
						Lines(5, 10).
						Placeholder(locales.StudyPointsInputHint()).
						Key("editor-points").
						Label(locales.FieldPoints()).
						Style(s.MinHeight(0), s.Width(s.Fill))
				}, locales.StudyPointsAutoHint())
				editorDurationRow(editor)
			})
		})

		// 校验错误放在滚动区外面：不管滚到哪里都能立刻看到。
		ui.Show(func() bool { return editor.Err.Get() != "" }, func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(icon.Alert).Style(
					s.Width(design.FontBody), s.Height(design.FontBody),
					s.TextColor(palette.Error),
				)
				ui.Text(editor.Err).Style(
					s.FontSize(design.FontSmall), s.TextColor(palette.Error),
					s.Grow(1), s.LineHeight(1.4),
				)
			})
		})

		components.Divider()

		// 底部动作：编辑时左删，右侧取消与保存。
		ui.Row().Style(s.Gap(design.SpaceSM), s.Align(s.Center)).Children(func() {
			if editing {
				components.DangerTextButton("delete-entry", locales.CommonDeleteThis(), func() {
					entryID := editor.EntryID
					editor.Open.Set(false)
					service.AskDeleteEntry(entryID)
				})
			}
			ui.Spacer()
			components.TextButton("cancel-editor", locales.CommonCancel(), func() {
				editor.Open.Set(false)
			})
			components.FilledButton("save-editor", locales.CommonSave(), nil, service.SaveEditor)
		})

		ui.Shortcut(ui.Cmd, ui.KeyEnter, service.SaveEditor)
	})
}

// editorTitle 返回弹窗标题：编辑、补记或写今天，三种语气。
//
// 参数 editing 表示正在编辑已有记录；date 是草稿归属的 "2006-01-02"。
func editorTitle(editing bool, date string) string {
	switch {
	case editing:
		return locales.StudyEditEntry()
	case date != utils.Today():
		return locales.StudyBackfillTitle(utils.DisplayDate(date))
	default:
		return locales.StudyWriteToday()
	}
}

// editorDateRow 构建日期与科目一行：日期在新建时可改、编辑时只读，科目带补全。
//
// 参数 editor 是弹窗草稿；service 提供已出现科目的补全列表；
// editing 表示是否在编辑已有记录；date 是当前草稿日期。
func editorDateRow(editor *Editor, service *Service, editing bool, date string) {
	palette := design.PaletteOf()

	ui.Row().Style(s.Gap(design.SpaceMD), s.Align(s.Start)).Children(func() {
		if editing {
			ui.Column().Style(s.Width(168), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Calendar).Style(
						s.Width(design.FontCaption), s.Height(design.FontCaption),
						s.TextColor(palette.OnSurfaceVariant),
					)
					ui.Text(locales.FieldDate()).Style(
						s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
					)
				})
				ui.Text(utils.DisplayDate(date)).Style(
					s.FontSize(design.FontBody), s.TextColor(palette.OnSurface), s.Padding(7, 0),
				)
			})
		} else {
			components.Field(locales.FieldDate(), func() {
				ui.DateInput(editor.Date).Key("editor-date").Label(locales.FieldDate())
			}, "").Style(s.Width(168))
		}
		components.Field(locales.FieldSubject(), func() {
			ui.Autocomplete(editor.Subject, service.Subjects).
				Placeholder(locales.StudyExampleSubject()).
				Key("editor-subject").
				Label(locales.FieldSubject()).
				AutoFocus()
		}, "").Style(s.Grow(1), s.MinWidth(0))
	})
}

// editorChapterRow 构建章、节两个可选输入框，以及它们下方的说明。
//
// 参数 editor 是弹窗草稿。
func editorChapterRow(editor *Editor) {
	palette := design.PaletteOf()

	ui.Row().Style(s.Gap(design.SpaceMD), s.Align(s.Start)).Children(func() {
		components.Field(locales.FieldChapter(), func() {
			ui.TextInput(editor.Chapter).
				Placeholder(locales.StudyExampleChapter()).
				Key("editor-chapter").
				Label(locales.FieldChapter())
		}, "").Style(s.Grow(1), s.MinWidth(0))
		components.Field(locales.FieldSection(), func() {
			ui.TextInput(editor.Section).
				Placeholder(locales.StudyExampleSection()).
				Key("editor-section").
				Label(locales.FieldSection())
		}, "").Style(s.Grow(1), s.MinWidth(0))
	})

	ui.Text(locales.StudyChapterSectionHint()).Style(
		s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant), s.LineHeight(1.5),
	)
}

// editorDurationRow 构建学习时长与备注一行。
//
// 参数 editor 是弹窗草稿。
func editorDurationRow(editor *Editor) {
	ui.Row().Style(s.Gap(design.SpaceMD), s.Align(s.Start)).Children(func() {
		components.Field(locales.StudyDurationLabel(), func() {
			ui.NumberInput(editor.Minutes, 0, 600, 5).
				Key("editor-minutes").
				Label(locales.StudyDurationLabel()).
				Style(s.Width(120))
		}, "").Style(s.Width(168))
		components.Field(locales.FieldNote(), func() {
			ui.TextArea(editor.Note).
				Lines(1, 3).
				Placeholder(locales.CommonOptional()).
				Key("editor-note").
				Label(locales.FieldNote()).
				Style(s.MinHeight(0), s.Width(s.Fill))
		}, "").Style(s.Grow(1), s.MinWidth(0))
	})
}
