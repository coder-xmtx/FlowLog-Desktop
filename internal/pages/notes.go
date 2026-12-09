package pages

import (
	"strings"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notes 是随笔页：按日期倒序的一列文字卡片，可以搜索。
//
// 随笔不按科目组织、也没有勾选，就是每天随手写下的东西。
func Notes(a *app.App) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		components.PageHeader(locales.JournalTitle(), func() string {
			q := strings.TrimSpace(a.NoteQuery.Get())
			if q != "" {
				return locales.JournalSearchCount(q, len(a.FilteredNotes()))
			}
			return locales.JournalCount(len(a.Notes.Get()))
		}, func() {
			ui.SearchField(a.NoteQuery).
				Placeholder(locales.JournalSearchHint()).Key("note-search").
				Label(locales.JournalSearch()).Style(s.Width(220), s.Height(design.ControlHeight))
			components.FilledButton("note-add", locales.JournalWrite(), icon.Pen, func() {
				a.OpenNoteEditor(a.Today.Peek(), "")
			})
		})

		notes := ui.NewMemoFunc(a.FilteredNotes, func(x, y []journal.Note) bool { return false })

		ui.Show(func() bool { return len(notes.Get()) == 0 }, func() {
			ui.Show(func() bool { return strings.TrimSpace(a.NoteQuery.Get()) != "" }, func() {
				components.EmptyState(icon.Search, locales.JournalNoMatching(),
					locales.JournalTryDifferentKeyword(), locales.SearchClear(), func() { a.NoteQuery.Set("") })
			}, func() {
				components.EmptyState(icon.Note, locales.JournalNoEntries(),
					locales.JournalWriteHint(), locales.JournalWriteFirst(), func() {
						a.OpenNoteEditor(a.Today.Peek(), "")
					})
			})
		}, func() {
			ui.ScrollView().Style(s.Grow(1), s.Padding(2, 32, 26), s.Gap(14)).Children(func() {
				ui.For(notes, func(n journal.Note) string { return n.ID }, func(n journal.Note) {
					noteCard(a, n)
				})
			})
		})
	})
}

// noteCard 是一条随笔：日期头、正文，以及悬停时出现的编辑与删除。
func noteCard(a *app.App, note journal.Note) {
	p := design.PaletteOf()
	rel := utils.RelativeDay(note.Date)
	hovered := ui.NewSignal(false)

	card := ui.Column().Key("note-"+note.ID).Style(
		s.Padding(20, 22), s.Gap(10), s.Radius(design.RadiusMD),
		s.Background(cardSurface()),
		s.Shadow(
			s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(23, 32, 74, 0.04)},
			s.BoxShadow{Y: 6, Blur: 16, Color: s.RGBA(23, 32, 74, 0.05)},
		),
	)
	card.OnHover(func(in bool) { hovered.Set(in) })

	card.Children(func() {
		ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
			ui.Text(utils.DisplayDate(note.Date)).Style(
				s.FontSize(design.FontHeading), s.FontWeight(600), s.SingleLine(true), s.TextColor(p.OnSurface))
			ui.Text(utils.Weekday(utils.MustDate(note.Date))).Style(
				s.FontSize(design.FontSmall), s.TextColor(p.OnSurfaceVariant))
			if rel != "" {
				components.Chip(rel, components.TonePrimary)
			}
			ui.Spacer()
			if note.At != "" {
				ui.Text(note.At).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
			}
			hoverOnly(components.IconButton("note-edit-"+note.ID, locales.JournalEditEntry(), icon.Pen, func() {
				a.OpenNoteEditor(note.Date, note.ID)
			}), hovered)
			hoverOnly(components.IconButton("note-del-"+note.ID, locales.JournalDelete(), icon.Trash, func() {
				a.AskDeleteNote(note.ID)
			}), hovered)
		})

		ui.Dynamic(func() {
			highlightedText(note.Text, a.NoteQuery.Get(), design.FontBody, p.OnSurface).
				Style(s.LineHeight(1.65))
		})
	})
}

// NoteEditor 是写 / 改随笔的弹窗。
func NoteEditor(a *app.App) {
	ui.Show(func() bool { return a.NoteEditor.Open.Get() }, func() {
		noteEditor(a)
	})
}

// noteEditor 构建随笔编辑器本身：弹窗关掉时它整棵被移除，下次打开重新创建，
// 所以标题、删除按钮这些「打开时才知道」的东西直接读当时的草稿状态即可。
func noteEditor(a *app.App) {
	p := design.PaletteOf()
	ed := &a.NoteEditor
	editing := ed.ID != ""

	title := locales.JournalWrite()
	if editing {
		title = locales.JournalEdit()
	}

	components.Dialog(ed.Open, func() {
		ui.Column().Style(s.Width(560), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(design.FontHeading), s.FontWeight(600),
					s.TextColor(p.OnSurface), s.SingleLine(true))
				ui.Spacer()
				ui.Text(platform.CmdName+locales.CommonSaveShortcut()).Style(
					s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant))
				components.IconButton("close-note-editor", locales.CommonClose(), icon.Close, func() {
					ed.Open.Set(false)
				})
			})

			ui.Column().Style(s.Width(168)).Children(func() {
				ui.Field(locales.FieldDate(), func() {
					ui.DateInput(ed.Date).Key("note-date").Label(locales.FieldDate())
				})
			})

			ui.Field(locales.FieldContent(), func() {
				ui.TextArea(ed.Text).
					Lines(8, 16).
					Placeholder(locales.HomeWhatRemember()).Key("note-text").Label(locales.FieldContent())
			})

			ui.Show(func() bool { return ed.Err.Get() != "" }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Alert).Style(s.FontSize(design.FontBody), s.TextColor(p.Error))
					ui.Text(ed.Err).Style(s.FontSize(design.FontSmall), s.TextColor(p.Error), s.Grow(1))
				})
			})

			components.Divider()
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				if editing {
					components.DangerTextButton("delete-note", locales.CommonDeleteThis(), func() {
						id := ed.ID
						ed.Open.Set(false)
						a.AskDeleteNote(id)
					})
				}
				ui.Spacer()
				components.TextButton("cancel-note", locales.CommonCancel(), func() { ed.Open.Set(false) })
				components.FilledButton("save-note", locales.CommonSave(), nil, a.SaveNoteEditor)
			})
		})

		ui.Shortcut(ui.Cmd, ui.KeyEnter, func() { a.SaveNoteEditor() })
	})
}
