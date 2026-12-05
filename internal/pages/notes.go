package pages

import (
	"strings"

	"flowlog-desktop/internal/app"
	design "flowlog-desktop/internal/design"
	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo/ui"
)

// Notes 是随笔页：按日期倒序的一列文字卡片，可以搜索。
//
// 随笔不按科目组织、也没有勾选，就是每天随手写下的东西。
func Notes(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)
	notes := a.FilteredNotes()

	subtitle := locales.JournalCount(len(a.Notes))
	if strings.TrimSpace(a.NoteQuery) != "" {
		subtitle = locales.JournalSearchCount(strings.TrimSpace(a.NoteQuery), len(notes))
	}

	ui.Column(c).Grow(1).MinWidth(0).Children(func() {
		design.PageHeader(c, locales.JournalTitle(), subtitle, func() {
			search := ui.SearchField(c.Key("note-search"), &a.NoteQuery).
				Placeholder(locales.JournalSearchHint()).Label(locales.JournalSearch()).Width(220).
				Height(design.ControlHeight)
			_ = search
			design.FilledButton(c, "note-add", locales.JournalWrite(), design.IconPen, func() {
				a.OpenNoteEditor(a.Today, "")
			})
		})

		if len(notes) == 0 {
			if strings.TrimSpace(a.NoteQuery) != "" {
				design.EmptyState(c, design.IconSearch, locales.JournalNoMatching(),
					locales.JournalTryDifferentKeyword(), locales.SearchClear(), func() { a.NoteQuery = "" })
			} else {
				design.EmptyState(c, design.IconNote, locales.JournalNoEntries(),
					locales.JournalWriteHint(), locales.JournalWriteFirst(), func() {
						a.OpenNoteEditor(a.Today, "")
					})
			}
			return
		}

		a.NoteList.Key = func(i int) any {
			if i < 0 || i >= len(notes) {
				return i
			}
			return notes[i].ID
		}
		ui.List(c, &a.NoteList, len(notes), func(i int) {
			if i < 0 || i >= len(notes) {
				return
			}
			noteCard(c, a, notes[i])
		}).Grow(1).Padding(2, 32, 26).Gap(14)
		_ = p
	})
}

// noteCard 是一条随笔：日期头、正文，以及悬停时出现的编辑与删除。
func noteCard(c *ui.Context, a *app.App, note model.Note) {
	p := design.PaletteOf(c)
	rel := model.RelativeDay(note.Date)

	card := ui.Column(c.Key("note-"+note.ID)).Padding(20, 22).Gap(10).
		Radius(design.RadiusMD).Background(cardSurface(c)).
		Shadow(0, 1, 2, 0, ui.RGBA(23, 32, 74, 0.04)).
		Shadow(0, 6, 16, 0, ui.RGBA(23, 32, 74, 0.05))
	hovered := card.Hovered()

	card.Children(func() {
		ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
			ui.Text(c, model.DisplayDate(note.Date)).FontSize(design.FontHeading).
				FontWeight(600).SingleLine().TextColor(p.OnSurface)
			ui.Text(c, model.Weekday(model.MustDate(note.Date))).
				FontSize(design.FontSmall).TextColor(p.OnSurfaceVariant)
			if rel != "" {
				design.Chip(c, rel, design.TonePrimary)
			}
			ui.Spacer(c)
			if note.At != "" {
				ui.Text(c, note.At).FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
			}
			opacity := 0.45 + 0.55*boolFloat(hovered)
			edit := design.IconButton(c, "note-edit-"+note.ID, locales.JournalEditEntry(), design.IconPen, func() {
				a.OpenNoteEditor(note.Date, note.ID)
			})
			edit.Opacity(card.Animate("note-edit", opacity, design.MotionState.Duration))
			del := design.IconButton(c, "note-del-"+note.ID, locales.JournalDelete(), design.IconTrash, func() {
				a.AskDeleteNote(note.ID)
			})
			del.Opacity(card.Animate("note-del", opacity, design.MotionState.Duration))
		})

		highlightedText(c, note.Text, a.NoteQuery, design.FontBody, p.OnSurface).
			LineHeight(1.65)
	})
}

// NoteEditor 是写 / 改随笔的弹窗。
func NoteEditor(c *ui.Context, a *app.App) {
	if !a.NoteEditor.Open {
		return
	}
	p := design.PaletteOf(c)
	editing := a.NoteEditor.ID != ""

	title := locales.JournalWrite()
	if editing {
		title = locales.JournalEdit()
	}

	design.Dialog(c, &a.NoteEditor.Open, func() {
		_, windowHeight := c.Size()
		formHeight := windowHeight - 340
		if formHeight < 200 {
			formHeight = 200
		}

		ui.Column(c).Width(560).Gap(16).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(design.FontHeading).FontWeight(600).
					TextColor(p.OnSurface).SingleLine()
				ui.Spacer(c)
				ui.Text(c, app.CmdName+locales.CommonSaveShortcut()).FontSize(design.FontTiny).
					TextColor(p.OnSurfaceVariant)
				design.IconButton(c, "close-note-editor", locales.CommonClose(), design.IconClose, func() {
					a.NoteEditor.Open = false
				})
			})

			ui.Column(c).Width(168).Children(func() {
				ui.Field(c, locales.FieldDate(), func() {
					ui.DateInput(c.Key("note-date"), &a.NoteEditor.Date).Label(locales.FieldDate())
				})
			})

			ui.Field(c, locales.FieldContent(), func() {
				ui.TextArea(c.Key("note-text"), &a.NoteEditor.Text).Label(locales.FieldContent()).
					Lines(8, 16).
					Placeholder(locales.HomeWhatRemember())
			})

			if a.NoteEditor.Err != "" {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, design.IconAlert).FontSize(design.FontBody).TextColor(p.Error)
					ui.Text(c, a.NoteEditor.Err).FontSize(design.FontSmall).
						TextColor(p.Error).Grow(1)
				})
			}

			design.Divider(c)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if editing {
					design.DangerTextButton(c, "delete-note", locales.CommonDeleteThis(), func() {
						id := a.NoteEditor.ID
						a.NoteEditor.Open = false
						a.AskDeleteNote(id)
					})
				}
				ui.Spacer(c)
				design.TextButton(c, "cancel-note", locales.CommonCancel(), func() { a.NoteEditor.Open = false })
				design.FilledButton(c, "save-note", locales.CommonSave(), nil, a.SaveNoteEditor)
			})
		})

		if c.Shortcut(ui.Cmd, ui.KeyEnter) {
			a.SaveNoteEditor()
		}
	})
}
