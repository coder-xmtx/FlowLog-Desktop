package pages

import (
	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 写学记的弹窗：科目、章、节、要点与备注。
//
// 弹窗本身用 Material 3 的对话框样式；表单区域可滚动，错误提示与按钮固定在底部。
func StudyEditor(a *app.App) {
	ui.Show(func() bool { return a.Editor.Open.Get() }, func() {
		studyEditor(a)
	})
}

// studyEditor 构建编辑器本身：弹窗关掉时整棵被移除，下次打开重新创建。
func studyEditor(a *app.App) {
	p := design.PaletteOf()
	ed := &a.Editor
	editing := ed.EntryID != ""
	date := ed.Date.Peek().Format(utils.DateLayout)

	title := locales.StudyWriteToday()
	switch {
	case editing:
		title = locales.StudyEditEntry()
	case date != a.Today.Peek():
		title = locales.StudyBackfillTitle(utils.DisplayDate(date))
	}

	size := ui.Current().Size()

	components.Dialog(ed.Open, func() {
		// 表单高度跟着窗口走：窗口矮时表单自己滚动，按钮始终留在底部。
		formHeight := func() s.Length {
			h := size.Get().Height - 360
			if h < 180 {
				h = 180
			}
			return s.Px(h)
		}

		ui.Column().Style(s.Width(560), s.Gap(16)).Children(func() {
			// 标题行
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(design.FontHeading), s.FontWeight(600),
					s.TextColor(p.OnSurface), s.SingleLine(true))
				ui.Spacer()
				ui.Text(platform.CmdName+locales.CommonSaveShortcut()).Style(
					s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant))
				components.IconButton("close-editor", locales.CommonClose(), icon.Close, func() {
					ed.Open.Set(false)
				})
			})

			ui.ScrollView().Scrollbars(false).Style(s.MaxHeight(formHeight)).Children(func() {
				ui.Column().Style(s.Gap(14)).Children(func() {
					// 日期 + 科目
					ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
						if editing {
							ui.Column().Style(s.Width(168), s.Gap(6)).Children(func() {
								ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
									ui.Icon(icon.Calendar).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
									ui.Text(locales.FieldDate()).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
								})
								ui.Text(utils.DisplayDate(date)).Style(s.FontSize(design.FontBody), s.Padding(7, 0))
							})
						} else {
							ui.Column().Style(s.Width(168)).Children(func() {
								ui.Field(locales.FieldDate(), func() {
									ui.DateInput(ed.Date).Key("editor-date").Label(locales.FieldDate())
								})
							})
						}
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Field(locales.FieldSubject(), func() {
								ui.Autocomplete(ed.Subject, a.Subjects()).
									Placeholder(locales.StudyExampleSubject()).Key("editor-subject").
									Label(locales.FieldSubject()).AutoFocus()
							})
						})
					})

					// 章、节分成两个可选输入框
					ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Field(locales.FieldChapter(), func() {
								ui.TextInput(ed.Chapter).
									Placeholder(locales.StudyExampleChapter()).Key("editor-chapter").
									Label(locales.FieldChapter())
							})
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Field(locales.FieldSection(), func() {
								ui.TextInput(ed.Section).
									Placeholder(locales.StudyExampleSection()).Key("editor-section").
									Label(locales.FieldSection())
							})
						})
					})
					ui.Text(locales.StudyChapterSectionHint()).Style(
						s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant))

					ui.Field(locales.FieldPoints(), func() {
						ui.TextArea(ed.Points).
							Lines(5, 10).
							Placeholder(locales.StudyPointsInputHint()).Key("editor-points").Label(locales.FieldPoints())
					})
					ui.Text(locales.StudyPointsAutoHint()).Style(
						s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant))

					// 时长 + 备注
					ui.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
						ui.Column().Style(s.Width(168)).Children(func() {
							ui.Field(locales.StudyDurationLabel(), func() {
								ui.NumberInput(ed.Minutes, 0, 600, 5).Label(locales.StudyDurationLabel()).Style(s.Width(120))
							})
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Field(locales.FieldNote(), func() {
								ui.TextArea(ed.Note).
									Lines(1, 3).
									Placeholder(locales.CommonOptional()).Key("editor-note").Label(locales.FieldNote())
							})
						})
					})
				})
			})

			// 校验错误放在滚动区外面：不管表单滚到哪里，都能立刻看到。
			ui.Show(func() bool { return ed.Err.Get() != "" }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Alert).Style(s.FontSize(design.FontBody), s.TextColor(p.Error))
					ui.Text(ed.Err).Style(s.FontSize(design.FontSmall), s.TextColor(p.Error), s.Grow(1))
				})
			})

			components.Divider()
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				if editing {
					components.DangerTextButton("delete-entry", locales.CommonDeleteThis(), func() {
						ed.Open.Set(false)
						a.AskDeleteEntry(date, ed.EntryID)
					})
				}
				ui.Spacer()
				components.TextButton("cancel-editor", locales.CommonCancel(), func() { ed.Open.Set(false) })
				components.FilledButton("save-editor", locales.CommonSave(), nil, a.SaveEditor)
			})
		})

		ui.Shortcut(ui.Cmd, ui.KeyEnter, func() { a.SaveEditor() })
	})
}
