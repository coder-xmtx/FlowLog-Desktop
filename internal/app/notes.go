package app

import (
	"strings"
	"time"

	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/ui"
)

// 随笔的动作：写、改、删、搜索。
//
// 随笔和学记、待办是三套独立的数据；这里只碰 Notes 和数据库的 notes 表。

// NoteEditorState 是「写随笔」弹窗的草稿。
type NoteEditorState struct {
	// Open 表示弹窗是否显示。
	Open *ui.Signal[bool]
	// Date 是这条随笔所属的日期。
	Date *ui.Signal[time.Time]
	// ID 是正在编辑的随笔 ID；空字符串表示新增。
	ID string
	// Text 是正文。
	Text *ui.Signal[string]
	// Err 是校验失败时的提示。
	Err *ui.Signal[string]
}

// OpenNoteEditor 打开随笔编辑器：id 为空表示新增。
func (a *App) OpenNoteEditor(date, id string) {
	ed := &a.NoteEditor
	ed.Open.Set(true)
	ed.ID = id
	ed.Err.Set("")
	d := utils.MustDate(date)
	if d.IsZero() {
		d, _ = utils.ParseDate(a.Today.Peek())
	}
	ed.Date.Set(d)
	ed.Text.Set("")
	if id == "" {
		return
	}
	for _, note := range a.Notes.Peek() {
		if note.ID == id {
			ed.Text.Set(note.Text)
			ed.Date.Set(utils.MustDate(note.Date))
			return
		}
	}
}

// SaveNoteEditor 校验草稿并写入。
func (a *App) SaveNoteEditor() {
	a.NoteEditor.Err.Set("")
	text := strings.TrimSpace(a.NoteEditor.Text.Peek())
	if text == "" {
		a.NoteEditor.Err.Set(locales.ErrorWriteSomething())
		return
	}
	date := a.NoteEditor.Date.Peek().Format(utils.DateLayout)
	note := journal.Note{
		ID:   a.NoteEditor.ID,
		Date: date,
		Text: text,
		At:   time.Now().Format("15:04"),
	}
	if note.ID == "" {
		note.ID = utils.NewID()
	}
	if err := a.Store.SaveNote(note); err != nil {
		a.NoteEditor.Err.Set(err.Error())
		return
	}
	notes := a.Notes.Peek()
	if i := a.noteIndex(note.ID); i >= 0 {
		notes[i] = note
	} else {
		notes = append(notes, note)
	}
	a.Notes.Set(notes)
	a.sortNotes()
	a.NoteEditor.Open.Set(false)
	a.Toast(locales.CommonSaved(), locales.JournalTitleWith(utils.DisplayDate(date)))
}

// noteIndex 返回某条随笔在 Notes 里的下标。
func (a *App) noteIndex(id string) int {
	notes := a.Notes.Peek()
	for i := range notes {
		if notes[i].ID == id {
			return i
		}
	}
	return -1
}

// sortNotes 保持与数据库一致的顺序：日期倒序，同一天按写入时刻倒序。
func (a *App) sortNotes() {
	notes := a.Notes.Peek()
	// 切片很小（一年最多几百条），插入排序足够且稳定。
	for i := 1; i < len(notes); i++ {
		for j := i; j > 0; j-- {
			x, y := notes[j-1], notes[j]
			before := x.Date > y.Date || (x.Date == y.Date && x.At > y.At)
			if !before {
				break
			}
			notes[j-1], notes[j] = y, x
		}
	}
	a.Notes.Set(notes)
}

// AskDeleteNote 弹出确认，删掉一条随笔。
func (a *App) AskDeleteNote(id string) {
	i := a.noteIndex(id)
	if i < 0 {
		return
	}
	text := firstLine(a.Notes.Peek()[i].Text)
	a.Confirm.Title.Set(locales.JournalDeleteConfirm())
	a.Confirm.Message.Set(locales.JournalDeleteMessage(text))
	a.Confirm.Yes.Set(locales.CommonDelete())
	a.Confirm.YesFunc = func() { a.DeleteNote(id) }
	a.Confirm.Open.Set(true)
}

// DeleteNote 删除一条随笔，并给一次撤销的机会。
func (a *App) DeleteNote(id string) {
	i := a.noteIndex(id)
	if i < 0 {
		return
	}
	notes := a.Notes.Peek()
	removed := notes[i]
	if err := a.Store.DeleteNote(id); err != nil {
		a.ToastError(locales.JournalDeleteFailed(), err.Error())
		return
	}
	a.Notes.Set(append(notes[:i:i], notes[i+1:]...))
	a.ToastUndo(locales.JournalDeleted(), locales.CommonUndo(), func() {
		if err := a.Store.SaveNote(removed); err != nil {
			a.ToastError(locales.JournalRestoreFailed(), err.Error())
			return
		}
		a.Notes.Set(append(a.Notes.Peek(), removed))
		a.sortNotes()
	})
}

// FilteredNotes 按搜索词筛选随笔，日期倒序。
//
// 空搜索返回全部；命中的文字由页面负责高亮。
// 在绑定或记忆值里调用：它读 NoteQuery 与 Notes，会跟着两者变。
func (a *App) FilteredNotes() []journal.Note {
	q := strings.TrimSpace(a.NoteQuery.Get())
	notes := a.Notes.Get()
	if q == "" {
		return notes
	}
	out := make([]journal.Note, 0, len(notes))
	for _, note := range notes {
		if utils.QueryHit(note.Text, q) || utils.QueryHit(utils.DisplayDate(note.Date), q) {
			out = append(out, note)
		}
	}
	return out
}

// firstLine 取多行文本的第一行，用于确认框里的一句话摘要。
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// TodayNoteCount 返回今天写了几条随笔。
func (a *App) TodayNoteCount() int {
	n := 0
	today := a.Today.Peek()
	for _, note := range a.Notes.Peek() {
		if note.Date == today {
			n++
		}
	}
	return n
}
