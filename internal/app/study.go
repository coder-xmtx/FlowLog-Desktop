package app

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/shared/lang/locales"
)

// 学记（原来的「日记」）的动作：筛选、编辑、删除与撤销。
//
// 页面只负责把这些状态画出来；这里的每个方法都会顺手处理落库与提示。

// HasFilter 报告当前有没有筛选条件。
//
// 界面在绑定里调用它，所以用 Get：它跟着筛选条件变。
func (a *App) HasFilter() bool {
	return a.SubjectFilter.Get() != "" || strings.TrimSpace(a.Query.Get()) != ""
}

// ClearFilters 清空科目筛选与搜索词，回到全部记录。
func (a *App) ClearFilters() {
	a.SubjectFilter.Set("")
	a.Query.Set("")
	a.FocusSearch.Set(false)
}

// VisibleDay 是学记页上的一张卡片：一天，和它当前可见的记录。
type VisibleDay struct {
	// Date 是这一天的 "2006-01-02"。
	Date string
	// Day 是原始的记录，页面用它读要点条数等信息。
	Day model.Day
	// Entries 是当前筛选下要显示的记录。
	Entries []model.Entry
}

// studyFilter 算出当前的筛选结果。所有读都走 Get，让调用它的记忆值跟着变。
type studyFilter struct {
	days    []VisibleDay
	subject string
	query   string
	points  int
}

// filter 按科目筛选与搜索词算出要显示的日子与记录。
func (a *App) filter() studyFilter {
	subject := a.SubjectFilter.Get()
	query := strings.TrimSpace(a.Query.Get())
	today := a.Today.Get()

	f := studyFilter{subject: subject, query: query}
	for _, d := range a.Days.Get() {
		shown := shownEntries(d, subject, query)
		if subject == "" && query == "" {
			f.points += d.PointCount()
			f.days = append(f.days, VisibleDay{Date: d.Date, Day: d, Entries: d.Entries})
			continue
		}
		if d.Date == today && !d.HasEntries() {
			continue
		}
		if len(shown) == 0 {
			continue
		}
		entries := make([]model.Entry, 0, len(shown))
		for _, i := range shown {
			entries = append(entries, d.Entries[i])
			f.points += len(d.Entries[i].Points)
		}
		f.days = append(f.days, VisibleDay{Date: d.Date, Day: d, Entries: entries})
	}
	return f
}

// VisibleDays 返回当前筛选下要显示的每一天。在记忆值或绑定里调用。
func (a *App) VisibleDays() []VisibleDay {
	return a.filter().days
}

// VisibleDayOf 返回某一天在当前筛选下的样子。在绑定或记忆值里调用。
func (a *App) VisibleDayOf(date string) VisibleDay {
	day := a.DayShown(date)
	shown := shownEntries(day, a.SubjectFilter.Get(), strings.TrimSpace(a.Query.Get()))
	out := VisibleDay{Date: date, Day: day}
	for _, i := range shown {
		out.Entries = append(out.Entries, day.Entries[i])
	}
	return out
}

// SetPointDone 勾上或取消一个要点，并落库。
func (a *App) SetPointDone(date, entryID, pointID string, done bool) {
	di := a.DayIndex(date)
	if di < 0 {
		return
	}
	days := a.Days.Peek()
	ei := days[di].EntryByID(entryID)
	if ei < 0 {
		return
	}
	for i := range days[di].Entries[ei].Points {
		if days[di].Entries[ei].Points[i].ID == pointID {
			if days[di].Entries[ei].Points[i].Done == done {
				return
			}
			days[di].Entries[ei].Points[i].Done = done
			a.Days.Set(days)
			a.Persist(date)
			return
		}
	}
}

// TotalPoints 返回全部学记里的要点条数。
func (a *App) TotalPoints() int {
	n := 0
	for i := range a.Days.Get() {
		n += a.Days.Peek()[i].PointCount()
	}
	return n
}

// FilterSummary 是学记页的副标题：说明当前在看什么。
//
// 有科目筛选时用「科目 · N 天 · M 条要点」，有搜索词时再加上「关键词」。
func (a *App) FilterSummary() string {
	f := a.filter()
	switch {
	case f.subject != "" && f.query != "":
		return locales.StudySummaryWithNameSubject(f.subject, f.query, len(f.days), f.points)
	case f.subject != "":
		return locales.StudySummaryWithName(f.subject, len(f.days), f.points)
	default:
		return locales.StudySummaryWith(f.query, len(f.days), f.points)
	}
}

// SubjectStat 是一个科目和它在全部记录里出现的次数。
type SubjectStat struct {
	// Name 是科目名。
	Name string
	// Count 是出现次数。
	Count int
}

// SubjectCounts 统计每个科目出现过多少次，按次数从多到少、同次数按名字排。
func (a *App) SubjectCounts() []SubjectStat {
	counts := make(map[string]int, 8)
	for _, d := range a.Days.Get() {
		for _, e := range d.Entries {
			if e.Subject == "" {
				continue
			}
			counts[e.Subject]++
		}
	}
	out := make([]SubjectStat, 0, len(counts))
	for name, n := range counts {
		out = append(out, SubjectStat{Name: name, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// shownEntries 返回一天在当前筛选下要显示的条目下标。
//
// 没有筛选时是全部条目；有科目筛选或搜索词时只留下命中的条目，
// 这样一张卡片里不会混着「为什么要显示它」看不出来的记录。
func shownEntries(day model.Day, subject, query string) []int {
	if subject == "" && query == "" {
		idx := make([]int, len(day.Entries))
		for i := range idx {
			idx[i] = i
		}
		return idx
	}
	out := make([]int, 0, len(day.Entries))
	for i, e := range day.Entries {
		if entryVisible(e, subject, query) {
			out = append(out, i)
		}
	}
	return out
}

// entryVisible 报告一条记录是否满足当前的科目筛选与搜索词。
func entryVisible(e model.Entry, subject, query string) bool {
	if subject != "" && e.Subject != subject {
		return false
	}
	if query == "" {
		return true
	}
	return EntryMatches(e, query)
}

// EntryMatches 报告一条记录里有没有 q（大小写不敏感）。
//
// 参数 q 是已经去掉首尾空白的搜索词。
func EntryMatches(e model.Entry, q string) bool {
	if model.QueryHit(e.Subject, q) || model.QueryHit(e.Chapter, q) ||
		model.QueryHit(e.Section, q) || model.QueryHit(e.Note, q) {
		return true
	}
	for _, p := range e.Points {
		if model.QueryHit(p.Text, q) {
			return true
		}
	}
	return false
}

// Subjects 汇总出现过的科目，用于输入框补全。
func (a *App) Subjects() []string {
	seen := make(map[string]bool, 8)
	out := make([]string, 0, 8)
	for _, d := range a.Days.Get() {
		for _, e := range d.Entries {
			if e.Subject == "" || seen[e.Subject] {
				continue
			}
			seen[e.Subject] = true
			out = append(out, e.Subject)
		}
	}
	return out
}

// ---------------------------------------------------------------- 编辑器

// OpenEditor 打开编辑器：entryID 为空表示新增。
//
// 正在按某个科目筛选时，新增的记录默认沿用这个科目。
func (a *App) OpenEditor(date, entryID string) {
	ed := &a.Editor
	ed.Open.Set(true)
	d := model.MustDate(date)
	if d.IsZero() {
		d, _ = model.ParseDate(a.Today.Peek())
	}
	ed.Date.Set(d)
	ed.EntryID = entryID
	ed.Err.Set("")
	ed.Subject.Set("")
	ed.Chapter.Set("")
	ed.Section.Set("")
	ed.Points.Set("")
	ed.Note.Set("")
	ed.Minutes.Set(0)

	if entryID == "" {
		ed.Subject.Set(a.SubjectFilter.Peek())
		return
	}
	day := a.Day(date)
	i := day.EntryByID(entryID)
	if i < 0 {
		return
	}
	e := day.Entries[i]
	ed.Subject.Set(e.Subject)
	ed.Chapter.Set(e.Chapter)
	ed.Section.Set(e.Section)
	ed.Note.Set(e.Note)
	ed.Minutes.Set(float64(e.Minutes))
	lines := make([]string, 0, len(e.Points))
	for _, p := range e.Points {
		lines = append(lines, p.Text)
	}
	ed.Points.Set(strings.Join(lines, "\n"))
}

// SaveEditor 校验草稿并写入某一天。
//
// 校验失败时把原因写进 Editor.Err，弹窗不关闭。
func (a *App) SaveEditor() {
	// 每次保存都从「没有错误」开始，校验失败再写回原因。
	a.Editor.Err.Set("")
	subject := strings.TrimSpace(a.Editor.Subject.Peek())
	if subject == "" {
		a.Editor.Err.Set(locales.StudySubjectRequired())
		return
	}
	points := ParsePoints(a.Editor.Points.Peek())
	note := strings.TrimSpace(a.Editor.Note.Peek())
	if len(points) == 0 && note == "" {
		a.Editor.Err.Set(locales.StudyPointsOrNoteRequired())
		return
	}

	date := a.Editor.Date.Peek().Format(model.DateLayout)
	di := a.DayIndex(date)
	if di < 0 {
		a.Upsert(model.Day{Date: date, Entries: []model.Entry{}})
		di = a.DayIndex(date)
		if di < 0 {
			a.Editor.Err.Set(locales.StudyDayNotFound(date))
			return
		}
	}

	entry := model.Entry{
		ID:      a.Editor.EntryID,
		Subject: subject,
		Chapter: strings.TrimSpace(a.Editor.Chapter.Peek()),
		Section: strings.TrimSpace(a.Editor.Section.Peek()),
		Points:  points,
		Note:    note,
		Minutes: int(a.Editor.Minutes.Peek()),
		At:      time.Now().Format("15:04"),
	}

	days := a.Days.Peek()
	if entry.ID == "" {
		entry.ID = model.NewID()
		days[di].Entries = append(days[di].Entries, entry)
		a.Days.Set(days)
		a.Persist(date)
		a.Editor.Open.Set(false)
		a.Toast(locales.ToastRecorded(), locales.StudyWithPoints(subject, len(points)))
		return
	}

	j := days[di].EntryByID(entry.ID)
	if j < 0 {
		a.Editor.Err.Set(locales.StudyEntryGone())
		return
	}
	old := days[di].Entries[j]
	entry.At = old.At
	// 按文本对上旧要点，带过「已复习」与 ID，避免编辑一次就丢勾。
	for i := range entry.Points {
		for _, p := range old.Points {
			if p.Text == entry.Points[i].Text {
				entry.Points[i].ID = p.ID
				entry.Points[i].Done = p.Done
				break
			}
		}
	}
	days[di].Entries[j] = entry
	a.Days.Set(days)
	a.Persist(date)
	a.Editor.Open.Set(false)
	a.Toast(locales.CommonUpdated(), locales.StudyWithPoints(subject, len(entry.Points)))
}

// ParsePoints 把多行文本拆成要点，顺手去掉 Markdown 的列表符号。
func ParsePoints(s string) []model.Point {
	var out []model.Point
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		for _, prefix := range []string{"- ", "* ", "• ", "· "} {
			line = strings.TrimPrefix(line, prefix)
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		out = append(out, model.Point{ID: model.NewID(), Text: line})
	}
	return out
}

// ---------------------------------------------------------------- 删除

// AskDeleteEntry 弹出确认，删掉某一天里的某一条。
func (a *App) AskDeleteEntry(date, entryID string) {
	day := a.Day(date)
	i := day.EntryByID(entryID)
	if i < 0 {
		return
	}
	e := day.Entries[i]
	a.Confirm.Title.Set(locales.StudyDeleteConfirm())
	a.Confirm.Message.Set(locales.StudyDeleteEntryMessage(e.Subject, len(e.Points)))
	a.Confirm.Yes.Set(locales.CommonDelete())
	a.Confirm.YesFunc = func() { a.DeleteEntry(date, entryID) }
	a.Confirm.Open.Set(true)
}

// AskDeleteDay 弹出确认，删掉一整天的记录。待办不属于学记，不会一起删。
func (a *App) AskDeleteDay(date string) {
	day := a.Day(date)
	a.Confirm.Title.Set(locales.StudyDeleteSubjectConfirm(model.DisplayDate(date)))
	a.Confirm.Message.Set(locales.StudyDeleteDayMessage(len(day.Entries)))
	a.Confirm.Yes.Set(locales.CommonDelete())
	a.Confirm.YesFunc = func() { a.DeleteDay(date) }
	a.Confirm.Open.Set(true)
}

// DeleteEntry 删除一条记录，并给一次撤销的机会。
func (a *App) DeleteEntry(date, entryID string) {
	di := a.DayIndex(date)
	if di < 0 {
		return
	}
	days := a.Days.Peek()
	j := days[di].EntryByID(entryID)
	if j < 0 {
		return
	}
	removed := days[di].Entries[j]
	at := j
	days[di].Entries = append(days[di].Entries[:j], days[di].Entries[j+1:]...)
	a.Days.Set(days)
	a.Persist(date)

	a.ToastUndo(locales.ToastDeleted(removed.Subject), locales.CommonUndo(), func() {
		k := a.DayIndex(date)
		if k < 0 {
			a.Upsert(model.Day{Date: date, Entries: []model.Entry{}})
			k = a.DayIndex(date)
			if k < 0 {
				return
			}
		}
		days := a.Days.Peek()
		ents := days[k].Entries
		if at > len(ents) {
			at = len(ents)
		}
		ents = append(ents, model.Entry{})
		copy(ents[at+1:], ents[at:])
		ents[at] = removed
		days[k].Entries = ents
		a.Days.Set(days)
		a.Persist(date)
	})
}

// DeleteDay 清空一整天，并给一次撤销的机会。
func (a *App) DeleteDay(date string) {
	di := a.DayIndex(date)
	if di < 0 {
		return
	}
	days := a.Days.Peek()
	backup := days[di]
	days[di].Entries = []model.Entry{}
	a.Days.Set(days)
	a.Persist(date)

	a.ToastUndo(locales.ToastClearedSubject(model.DisplayDate(date)), locales.CommonUndo(), func() {
		a.Upsert(backup)
		a.Persist(date)
	})
}

// plural 返回「3 条」这样的数量词。
func plural(n int, unit string) string {
	return fmt.Sprintf("%d %s", n, unit)
}
