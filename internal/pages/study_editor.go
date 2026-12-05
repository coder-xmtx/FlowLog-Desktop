package pages

import (
	"flowlog-desktop/internal/app"
	design "flowlog-desktop/internal/design"
	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo/ui"
)

// 写学记的弹窗：科目、章、节、要点与备注。
//
// 弹窗本身用 Material 3 的对话框样式；表单区域可滚动，错误提示与按钮固定在底部。
func StudyEditor(c *ui.Context, a *app.App) {
	if !a.Editor.Open {
		return
	}
	p := design.PaletteOf(c)
	editing := a.Editor.EntryID != ""

	title := locales.StudyWriteToday()
	switch {
	case editing:
		title = locales.StudyEditEntry()
	case a.Editor.Date.Format(model.DateLayout) != a.Today:
		title = locales.StudyBackfillTitle(model.DisplayDate(a.Editor.Date.Format(model.DateLayout)))
	}

	design.Dialog(c, &a.Editor.Open, func() {
		// 表单高度跟着窗口走：窗口矮时表单自己滚动，按钮始终留在底部。
		_, windowHeight := c.Size()
		formHeight := windowHeight - 360
		if formHeight < 180 {
			formHeight = 180
		}

		ui.Column(c).Width(560).Gap(16).Children(func() {
			// 标题行
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(design.FontHeading).FontWeight(600).
					TextColor(p.OnSurface).SingleLine()
				ui.Spacer(c)
				ui.Text(c, app.CmdName+locales.CommonSaveShortcut()).FontSize(design.FontTiny).
					TextColor(p.OnSurfaceVariant)
				design.IconButton(c, "close-editor", locales.CommonClose(), design.IconClose, func() {
					a.Editor.Open = false
				})
			})

			ui.Scroll(c).Scrollbars(false).MaxHeight(formHeight).Children(func() {
				ui.Column(c).Gap(14).Children(func() {
					// 日期 + 科目
					ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
						if editing {
							ui.Column(c).Width(168).Gap(6).Children(func() {
								ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
									ui.Icon(c, design.IconCalendar).FontSize(design.FontCaption).
										TextColor(p.OnSurfaceVariant)
									ui.Text(c, locales.FieldDate()).FontSize(design.FontCaption).
										TextColor(p.OnSurfaceVariant)
								})
								ui.Text(c, model.DisplayDate(a.Editor.Date.Format(model.DateLayout))).
									FontSize(design.FontBody).Padding(7, 0)
							})
						} else {
							ui.Column(c).Width(168).Children(func() {
								ui.Field(c, locales.FieldDate(), func() {
									ui.DateInput(c.Key("editor-date"), &a.Editor.Date).Label(locales.FieldDate())
								})
							})
						}
						ui.Column(c).Grow(1).MinWidth(0).Children(func() {
							ui.Field(c, locales.FieldSubject(), func() {
								ui.Autocomplete(c.Key("editor-subject"), &a.Editor.Subject, a.Subjects()).
									Placeholder(locales.StudyExampleSubject()).Label(locales.FieldSubject()).AutoFocus()
							})
						})
					})

					// 章、节分成两个可选输入框
					ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
						ui.Column(c).Grow(1).MinWidth(0).Children(func() {
							ui.Field(c, locales.FieldChapter(), func() {
								ui.TextInput(c.Key("editor-chapter"), &a.Editor.Chapter).
									Label(locales.FieldChapter()).Placeholder(locales.StudyExampleChapter())
							})
						})
						ui.Column(c).Grow(1).MinWidth(0).Children(func() {
							ui.Field(c, locales.FieldSection(), func() {
								ui.TextInput(c.Key("editor-section"), &a.Editor.Section).
									Label(locales.FieldSection()).Placeholder(locales.StudyExampleSection())
							})
						})
					})
					ui.Text(c, locales.StudyChapterSectionHint()).
						FontSize(design.FontTiny).TextColor(p.OnSurfaceVariant)

					ui.Field(c, locales.FieldPoints(), func() {
						ui.TextArea(c.Key("editor-points"), &a.Editor.Points).Label(locales.FieldPoints()).
							Lines(5, 10).
							ScrollbarAxes(false, false).
							Placeholder(locales.StudyPointsInputHint())
					})
					ui.Text(c, locales.StudyPointsAutoHint()).
						FontSize(design.FontTiny).TextColor(p.OnSurfaceVariant)

					// 时长 + 备注
					ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
						ui.Column(c).Width(168).Children(func() {
							ui.Field(c, locales.StudyDurationLabel(), func() {
								design.NumberField(c, "editor-minutes", &a.Editor.Minutes, 0, 600, 5, 56, nil)
							})
						})
						ui.Column(c).Grow(1).MinWidth(0).Children(func() {
							ui.Field(c, locales.FieldNote(), func() {
								ui.TextArea(c.Key("editor-note"), &a.Editor.Note).Label(locales.FieldNote()).
									Lines(1, 3).
									ScrollbarAxes(false, false).
									Placeholder(locales.CommonOptional())
							})
						})
					})
				})
			})

			// 校验错误放在滚动区外面：不管表单滚到哪里，都能立刻看到。
			if a.Editor.Err != "" {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, design.IconAlert).FontSize(design.FontBody).TextColor(p.Error)
					ui.Text(c, a.Editor.Err).FontSize(design.FontSmall).TextColor(p.Error).Grow(1)
				})
			}

			design.Divider(c)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if editing {
					design.DangerTextButton(c, "delete-entry", locales.CommonDeleteThis(), func() {
						date := a.Editor.Date.Format(model.DateLayout)
						id := a.Editor.EntryID
						a.Editor.Open = false
						a.AskDeleteEntry(date, id)
					})
				}
				ui.Spacer(c)
				design.TextButton(c, "cancel-editor", locales.CommonCancel(), func() { a.Editor.Open = false })
				design.FilledButton(c, "save-editor", locales.CommonSave(), nil, a.SaveEditor)
			})
		})

		if c.Shortcut(ui.Cmd, ui.KeyEnter) {
			a.SaveEditor()
		}
	})
}
