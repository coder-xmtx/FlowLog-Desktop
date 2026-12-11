package studylog

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/clock"
	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/ui"
)

// VisibleDay 是学记页上的一张卡片：一天，和它当前筛选下要显示的记录。
type VisibleDay struct {
	// Date 是这一天的 "2006-01-02"。
	Date string
	// Day 是这一天完整的学记，页面用它读要点总数等信息。
	Day Day
	// Entries 是当前筛选下要显示的记录；没有筛选时就是全部记录。
	Entries []Entry
}

// SubjectCount 是一个科目和它在全部学记里出现的次数。
type SubjectCount struct {
	// Name 是科目名。
	Name string
	// Count 是出现次数（记录条数）。
	Count int
}

// Editor 是「写学记」对话框的草稿状态，由页面绑定、由服务读写。
type Editor struct {
	// Open 表示对话框是否打开。
	Open *ui.Signal[bool]
	// Date 是这条记录归属的日期。
	Date *ui.Signal[time.Time]
	// EntryID 是正在编辑的记录 ID；空字符串表示新增。
	EntryID string
	// Subject 是科目草稿。
	Subject *ui.Signal[string]
	// Chapter 是章草稿，可以为空。
	Chapter *ui.Signal[string]
	// Section 是节草稿，可以为空。
	Section *ui.Signal[string]
	// Points 是要点草稿，一行一条。
	Points *ui.Signal[string]
	// Note 是备注草稿，可以为空。
	Note *ui.Signal[string]
	// Minutes 是学习时长（分钟）草稿。
	Minutes *ui.Signal[float64]
	// Err 是校验失败时的提示；空字符串表示没有错误。
	Err *ui.Signal[string]
}

// Service 是学记功能对页面暴露的接口：持有内存里的学记分组与编辑器草稿，
// 读写都经过 Repository，界面只通过信号与这些方法工作。
type Service struct {
	// repo 是学记的持久化仓库。
	repo Repository
	// clock 提供应用统一的「今天」与「现在」。
	clock *clock.Clock
	// feedback 是全局提示与确认框中心。
	feedback *feedback.Center
	// days 是全部学记，按日期倒序分组，今天永远在列表里。
	days *ui.Signal[[]Day]
	// query 是学记页的搜索词。
	query *ui.Signal[string]
	// subjectFilter 是按科目筛选时选中的科目，空字符串表示全部科目。
	subjectFilter *ui.Signal[string]
	// focusSearch 置真时页面把焦点送回搜索框，随后自己复位成 false。
	focusSearch *ui.Signal[bool]
	// revealDate 是从侧边栏月历点中的日期：页面把对应的一行滚到可见处后清空。
	revealDate *ui.Signal[string]
	// editor 是「写学记」对话框的草稿。
	editor Editor
}

// New 创建学记服务，并在构造时同步读出全部学记、补上今天这一天空卡片。
//
// 参数 repo 是学记仓库；clk 是应用时钟，提供「今天」与编辑器默认日期；
// fb 是全局反馈中心，保存、删除与撤销的提示都交给它。
func New(repo Repository, clk *clock.Clock, fb *feedback.Center) (*Service, error) {
	entries, err := repo.All(context.Background())
	if err != nil {
		return nil, fmt.Errorf("加载学记: %w", err)
	}
	now := clk.Now.Peek()
	return &Service{
		repo:          repo,
		clock:         clk,
		feedback:      fb,
		days:          ui.NewSignalFunc(groupDays(entries, clk.Today.Peek()), nil),
		query:         ui.NewSignal(""),
		subjectFilter: ui.NewSignal(""),
		focusSearch:   ui.NewSignal(false),
		revealDate:    ui.NewSignal(""),
		editor: Editor{
			Open:    ui.NewSignal(false),
			Date:    ui.NewSignal(now),
			Subject: ui.NewSignal(""),
			Chapter: ui.NewSignal(""),
			Section: ui.NewSignal(""),
			Points:  ui.NewSignal(""),
			Note:    ui.NewSignal(""),
			Minutes: ui.NewSignal(float64(0)),
			Err:     ui.NewSignal(""),
		},
	}, nil
}

// Days 返回按日期倒序分组的学记信号，今天永远在列表里（哪怕还没有记录）。
//
// 页面把信号交给 For 与记忆值使用；写操作由服务负责，不要在页面里直接修改切片。
func (s *Service) Days() *ui.Signal[[]Day] {
	return s.days
}

// Query 返回搜索词信号。
func (s *Service) Query() *ui.Signal[string] {
	return s.query
}

// SubjectFilter 返回科目筛选信号，空字符串表示全部科目。
func (s *Service) SubjectFilter() *ui.Signal[string] {
	return s.subjectFilter
}

// FocusSearch 返回「把焦点送回搜索框」的请求信号。
//
// 工作区在按下 Ctrl/Cmd+F 之类快捷键时把它置真；学记页在绑定里监听它，
// 把焦点交给搜索框后复位成 false。服务本身不读这个信号。
func (s *Service) FocusSearch() *ui.Signal[bool] {
	return s.focusSearch
}

// RevealDate 返回「把某一天的卡片滚到可见处」的请求信号。
//
// 侧边栏月历点中一天后写入日期，页面完成滚动后把它复位成空字符串。
func (s *Service) RevealDate() *ui.Signal[string] {
	return s.revealDate
}

// VisibleDays 返回当前筛选下要显示的每一天：按日期倒序。
//
// 没有筛选时包含全部日子（今天没有记录也保留一张空卡片，方便直接补写）；
// 有科目筛选或搜索词时只返回确实有命中记录的日子，且只带命中的记录。
// 应在绑定或记忆值里调用：它读 Days、Query 与 SubjectFilter，会跟着它们变。
func (s *Service) VisibleDays() []VisibleDay {
	days := s.days.Get()
	subject := s.subjectFilter.Get()
	query := strings.TrimSpace(s.query.Get())

	visible := make([]VisibleDay, 0, len(days))
	for _, day := range days {
		if subject == "" && query == "" {
			visible = append(visible, VisibleDay{Date: day.Date, Day: day, Entries: day.Entries})
			continue
		}
		entries := day.VisibleEntries(subject, query)
		if len(entries) == 0 {
			continue
		}
		visible = append(visible, VisibleDay{Date: day.Date, Day: day, Entries: entries})
	}
	return visible
}

// DayOf 返回某一天的学记；没有这一天时返回只有日期的空 Day（不写库）。
//
// 参数 date 是 "2006-01-02"。应在绑定或记忆值里调用：它读 Days。
func (s *Service) DayOf(date string) Day {
	for _, day := range s.days.Get() {
		if day.Date == date {
			return day
		}
	}
	return Day{Date: date, Entries: []Entry{}}
}

// HasEntries 报告某一天有没有学记记录。
//
// 参数 date 是 "2006-01-02"。应在绑定或记忆值里调用：它读 Days。
func (s *Service) HasEntries(date string) bool {
	for _, day := range s.days.Get() {
		if day.Date == date {
			return day.HasEntries()
		}
	}
	return false
}

// CalendarMark 报告侧边栏月历是否要给某一天打点：这一天有学记记录。
//
// 参数 date 是 "2006-01-02"。应在绑定或记忆值里调用：它读 Days。
func (s *Service) CalendarMark(date string) bool {
	return s.HasEntries(date)
}

// Subjects 汇总出现过的科目，按首次出现的顺序返回，用于编辑器输入框补全。
//
// 应在绑定或记忆值里调用：它读 Days。
func (s *Service) Subjects() []string {
	seen := make(map[string]bool, 8)
	subjects := make([]string, 0, 8)
	for _, day := range s.days.Get() {
		for _, entry := range day.Entries {
			if entry.Subject == "" || seen[entry.Subject] {
				continue
			}
			seen[entry.Subject] = true
			subjects = append(subjects, entry.Subject)
		}
	}
	return subjects
}

// SubjectCounts 统计每个科目出现的记录条数，按次数从多到少、同次数按名字排序。
//
// 应在绑定或记忆值里调用：它读 Days。
func (s *Service) SubjectCounts() []SubjectCount {
	counts := make(map[string]int, 8)
	for _, day := range s.days.Get() {
		for _, entry := range day.Entries {
			if entry.Subject == "" {
				continue
			}
			counts[entry.Subject]++
		}
	}
	subjects := make([]SubjectCount, 0, len(counts))
	for name, count := range counts {
		subjects = append(subjects, SubjectCount{Name: name, Count: count})
	}
	sort.Slice(subjects, func(left, right int) bool {
		if subjects[left].Count != subjects[right].Count {
			return subjects[left].Count > subjects[right].Count
		}
		return subjects[left].Name < subjects[right].Name
	})
	return subjects
}

// Stats 汇总全部学记：有记录的天数、记录与要点条数、已复习条数与连续记录天数。
//
// 应在绑定或记忆值里调用：它读 Days 与 Today。
func (s *Service) Stats() Stats {
	stats := Stats{}
	written := make(map[string]bool, 8)
	for _, day := range s.days.Get() {
		if !day.HasEntries() {
			continue
		}
		written[day.Date] = true
		stats.Days++
		stats.Entries += len(day.Entries)
		stats.Points += day.PointCount()
		stats.DonePoints += day.DonePointCount()
	}
	stats.Streak = streakCount(written, s.clock.Today.Get())
	return stats
}

// TotalPoints 返回全部学记的要点总条数。
//
// 应在绑定或记忆值里调用：它读 Days。
func (s *Service) TotalPoints() int {
	total := 0
	for _, day := range s.days.Get() {
		total += day.PointCount()
	}
	return total
}

// HasFilter 报告当前有没有筛选条件（科目筛选或非空搜索词）。
//
// 应在绑定或记忆值里调用：它读 Query 与 SubjectFilter。
func (s *Service) HasFilter() bool {
	return s.subjectFilter.Get() != "" || strings.TrimSpace(s.query.Get()) != ""
}

// ClearFilters 清空搜索词与科目筛选，回到显示全部记录。
func (s *Service) ClearFilters() {
	s.query.Set("")
	s.subjectFilter.Set("")
}

// SetPointDone 勾上或取消一条要点并立即写库。
//
// 参数 entryID 是记录 ID；pointID 是要点 ID；done 是勾选后的状态。
// 记录或要点不存在、状态本来就没变时什么也不做；写库失败时提示用户并保持内存不变。
func (s *Service) SetPointDone(entryID, pointID string, done bool) {
	entry, ok := s.entryByID(entryID)
	if !ok {
		return
	}
	pointIndex := -1
	for index := range entry.Points {
		if entry.Points[index].ID == pointID {
			pointIndex = index
			break
		}
	}
	if pointIndex < 0 || entry.Points[pointIndex].Done == done {
		return
	}

	points := make([]Point, len(entry.Points))
	copy(points, entry.Points)
	points[pointIndex].Done = done
	entry.Points = points

	if err := s.repo.Save(context.Background(), entry); err != nil {
		s.feedback.Error(locales.StudySaveFailed(), err.Error())
		return
	}
	s.putEntry(entry)
}

// Editor 返回「写学记」对话框的草稿，页面绑定它的信号来画对话框。
func (s *Service) Editor() *Editor {
	return &s.editor
}

// OpenEditor 打开「写学记」对话框并载入草稿。
//
// 参数 date 是记录归属日期，格式 "2006-01-02"，为空或非法时用今天；
// entryID 是要编辑的记录 ID，为空表示新增，新增时沿用当前的科目筛选。
// 找不到 entryID 对应的记录时保留对话框并把原因写进 Editor.Err。
func (s *Service) OpenEditor(date, entryID string) {
	editor := &s.editor
	editor.Open.Set(true)
	editor.EntryID = entryID
	editor.Err.Set("")
	editor.Subject.Set("")
	editor.Chapter.Set("")
	editor.Section.Set("")
	editor.Points.Set("")
	editor.Note.Set("")
	editor.Minutes.Set(0)

	day := utils.MustDate(date)
	if day.IsZero() {
		day = s.today()
	}
	editor.Date.Set(day)

	if entryID == "" {
		editor.Subject.Set(s.subjectFilter.Peek())
		return
	}
	entry, ok := s.entryByID(entryID)
	if !ok {
		editor.Err.Set("这条记录已不存在，可能刚被删除。")
		return
	}
	if entryDay := utils.MustDate(entry.Date); !entryDay.IsZero() {
		editor.Date.Set(entryDay)
	}
	editor.Subject.Set(entry.Subject)
	editor.Chapter.Set(entry.Chapter)
	editor.Section.Set(entry.Section)
	editor.Note.Set(entry.Note)
	editor.Minutes.Set(float64(entry.Minutes))
	lines := make([]string, 0, len(entry.Points))
	for _, point := range entry.Points {
		lines = append(lines, point.Text)
	}
	editor.Points.Set(strings.Join(lines, "\n"))
}

// SaveEditor 校验编辑器草稿并写入仓库；成功后刷新内存、关闭对话框并弹一条提示。
//
// 校验失败时把原因写进 Editor.Err，对话框保持打开；写库失败时弹错误提示，
// 内存与对话框都保持原样。编辑已有记录时沿用它的写入时刻，并把同名要点的
// ID 与「已复习」状态带过去。
func (s *Service) SaveEditor() {
	editor := &s.editor
	editor.Err.Set("")

	subject := strings.TrimSpace(editor.Subject.Peek())
	if subject == "" {
		editor.Err.Set("请填写科目，例如「计算机组成原理」。")
		return
	}
	points := ParsePoints(editor.Points.Peek())
	note := strings.TrimSpace(editor.Note.Peek())
	if len(points) == 0 && note == "" {
		editor.Err.Set("至少填写一条要点，或写一段备注。")
		return
	}

	day := editor.Date.Peek()
	if day.IsZero() {
		day = s.today()
	}

	editing := editor.EntryID != ""
	var existing Entry
	if editing {
		found := false
		existing, found = s.entryByID(editor.EntryID)
		if !found {
			editor.Err.Set("这条记录已不存在，可能刚被删除。")
			return
		}
	}

	entry := Entry{
		ID:      editor.EntryID,
		Date:    day.Format(utils.DateLayout),
		Subject: subject,
		Chapter: strings.TrimSpace(editor.Chapter.Peek()),
		Section: strings.TrimSpace(editor.Section.Peek()),
		Note:    note,
		Minutes: int(editor.Minutes.Peek()),
	}
	if entry.Minutes < 0 {
		entry.Minutes = 0
	}
	if editing {
		entry.CreatedAt = existing.CreatedAt
	} else {
		entry.ID = utils.NewID()
		entry.CreatedAt = time.Now()
	}
	entry.Points = assignPoints(points, existing.Points)

	if err := s.repo.Save(context.Background(), entry); err != nil {
		s.feedback.Error(locales.StudySaveFailed(), err.Error())
		return
	}

	s.putEntry(entry)
	editor.Open.Set(false)
	if editing {
		s.feedback.Success(locales.CommonUpdated(), locales.StudyWithPoints(entry.Subject, len(entry.Points)))
		return
	}
	s.feedback.Success(locales.ToastRecorded(), locales.StudyWithPoints(entry.Subject, len(entry.Points)))
}

// AskDeleteEntry 弹出确认框删除一条学记；确认后删除并给一次撤销机会，撤销时重新写库。
//
// 参数 entryID 是要删除的记录 ID；找不到这条记录时什么也不做。
func (s *Service) AskDeleteEntry(entryID string) {
	entry, ok := s.entryByID(entryID)
	if !ok {
		return
	}
	s.feedback.Ask(feedback.Request{
		Title:        "删除这条记录？",
		Message:      fmt.Sprintf("%s · %d 条要点，删除后可以撤销。", entry.Subject, len(entry.Points)),
		ConfirmLabel: "删除",
		CancelLabel:  "取消",
		Danger:       true,
		OnConfirm:    func() { s.deleteEntry(entry) },
	})
}

// AskDeleteDay 弹出确认框清空一整天的学记；确认后删除并给一次撤销机会，撤销时重新写库。
//
// 参数 date 是要清空的日期，格式 "2006-01-02"；这一天没有记录时什么也不做。
func (s *Service) AskDeleteDay(date string) {
	day := s.dayPeek(date)
	if !day.HasEntries() {
		return
	}
	backup := make([]Entry, len(day.Entries))
	copy(backup, day.Entries)
	s.feedback.Ask(feedback.Request{
		Title:        fmt.Sprintf("删除 %s 的全部记录？", utils.DisplayDate(date)),
		Message:      fmt.Sprintf("%d 条学习记录，删除后可以撤销。", len(backup)),
		ConfirmLabel: "删除",
		CancelLabel:  "取消",
		Danger:       true,
		OnConfirm:    func() { s.deleteDay(date, backup) },
	})
}

// EnsureToday 保证「今天」在日期列表里有一张空卡片；已经存在时什么也不做。
//
// 服务在视图上下文之外创建，不能自己监听时钟信号：应用启动时由 New 调用一次，
// 跨零点后由 app 在日期变化时调用（例如时钟信号变化的回调里）。它可能写信号，
// 因此不要放在渲染绑定里调用；找不到今天时会插入一张按日期排好序的空卡片。
func (s *Service) EnsureToday() {
	today := s.clock.Today.Peek()
	if dayIndex(s.days.Peek(), today) >= 0 {
		return
	}
	s.days.Set(insertDay(s.days.Peek(), Day{Date: today, Entries: []Entry{}}))
}

// deleteEntry 删除一条学记并同步内存；成功后给一次撤销机会，撤销时原样写回。
//
// 参数 entry 是删除前的完整记录，撤销时用它恢复。
func (s *Service) deleteEntry(entry Entry) {
	if err := s.repo.Delete(context.Background(), entry.ID); err != nil {
		s.feedback.Error(locales.StudyDeleteFailed(), err.Error())
		return
	}
	s.removeEntry(entry.ID)
	s.feedback.Undo(locales.ToastDeleted(entry.Subject), locales.CommonUndo(), func() {
		if err := s.repo.Save(context.Background(), entry); err != nil {
			s.feedback.Error(locales.StudyRestoreFailed(), err.Error())
			return
		}
		s.putEntry(entry)
	})
}

// deleteDay 清空一整天的学记并同步内存；成功后给一次撤销机会，撤销时逐条写回。
//
// 参数 date 是要清空的日期；entries 是删除前的全部记录，撤销时用它们恢复。
func (s *Service) deleteDay(date string, entries []Entry) {
	if err := s.repo.DeleteDate(context.Background(), date); err != nil {
		s.feedback.Error(locales.StudyDeleteFailed(), err.Error())
		return
	}
	s.clearDay(date)
	s.feedback.Undo(locales.ToastClearedSubject(utils.DisplayDate(date)), locales.CommonUndo(), func() {
		for _, entry := range entries {
			if err := s.repo.Save(context.Background(), entry); err != nil {
				s.feedback.Error(locales.StudyRestoreFailed(), err.Error())
				return
			}
		}
		days := s.days.Peek()
		for _, entry := range entries {
			days = upsertEntry(days, entry)
		}
		s.days.Set(days)
	})
}

// dayPeek 返回某一天的学记，不订阅信号，供事件处理里读当前列表。
//
// 参数 date 是 "2006-01-02"；没有这一天时返回只有日期的空 Day。
func (s *Service) dayPeek(date string) Day {
	for _, day := range s.days.Peek() {
		if day.Date == date {
			return day
		}
	}
	return Day{Date: date, Entries: []Entry{}}
}

// entryByID 在内存列表里按 ID 找一条学记。
//
// 参数 entryID 是记录 ID；返回找到的记录与是否找到。
func (s *Service) entryByID(entryID string) (Entry, bool) {
	for _, day := range s.days.Peek() {
		for _, entry := range day.Entries {
			if entry.ID == entryID {
				return entry, true
			}
		}
	}
	return Entry{}, false
}

// putEntry 把一条已经写入仓库的学记同步进内存列表。
//
// 参数 entry 是保存成功的记录。
func (s *Service) putEntry(entry Entry) {
	s.days.Set(upsertEntry(s.days.Peek(), entry))
}

// removeEntry 从内存列表里移除一条学记；空掉的非今天不再保留。
//
// 参数 entryID 是要移除的记录 ID。
func (s *Service) removeEntry(entryID string) {
	today := s.clock.Today.Peek()
	current := s.days.Peek()
	updated := make([]Day, 0, len(current))
	for _, day := range current {
		entries := make([]Entry, 0, len(day.Entries))
		for _, entry := range day.Entries {
			if entry.ID != entryID {
				entries = append(entries, entry)
			}
		}
		day.Entries = entries
		if !day.HasEntries() && day.Date != today {
			continue
		}
		updated = append(updated, day)
	}
	s.days.Set(updated)
}

// clearDay 清空内存列表里某一天的记录；空掉的非今天不再保留。
//
// 参数 date 是要清空的 "2006-01-02"。
func (s *Service) clearDay(date string) {
	today := s.clock.Today.Peek()
	current := s.days.Peek()
	updated := make([]Day, 0, len(current))
	for _, day := range current {
		if day.Date == date {
			day = Day{Date: date, Entries: []Entry{}}
		}
		if !day.HasEntries() && day.Date != today {
			continue
		}
		updated = append(updated, day)
	}
	s.days.Set(updated)
}

// today 返回应用时钟里的今天；时钟值解析失败时退回系统当前日期。
func (s *Service) today() time.Time {
	if day, err := utils.ParseDate(s.clock.Today.Peek()); err == nil {
		return day
	}
	return time.Now()
}

// groupDays 把仓库读出的记录按日期分组，并补上今天这一张空卡片。
//
// 参数 entries 是全部记录（按日期倒序、同一天按写入时刻正序读出）；today 是今天。
// 返回按日期倒序的视图分组，今天永远在列表里，所有切片都不为 nil。
func groupDays(entries []Entry, today string) []Day {
	days := make([]Day, 0, len(entries)+1)
	indexes := make(map[string]int, len(entries))
	for _, entry := range entries {
		position, ok := indexes[entry.Date]
		if !ok {
			position = len(days)
			indexes[entry.Date] = position
			days = append(days, Day{Date: entry.Date, Entries: []Entry{}})
		}
		days[position].Entries = append(days[position].Entries, entry)
	}
	sort.SliceStable(days, func(left, right int) bool {
		return days[left].Date > days[right].Date
	})
	if dayIndex(days, today) < 0 {
		days = insertDay(days, Day{Date: today, Entries: []Entry{}})
	}
	for position := range days {
		days[position].Normalize()
	}
	return days
}

// dayIndex 返回某一天在分组列表里的下标；没有这一天返回 -1。
//
// 参数 days 是按日期倒序的分组；date 是 "2006-01-02"。
func dayIndex(days []Day, date string) int {
	for index := range days {
		if days[index].Date == date {
			return index
		}
	}
	return -1
}

// insertDay 返回插入一天后的新切片，保持列表按日期倒序。
//
// 参数 days 是当前分组；day 是要插入的一天。
func insertDay(days []Day, day Day) []Day {
	position := sort.Search(len(days), func(index int) bool {
		return days[index].Date <= day.Date
	})
	inserted := make([]Day, 0, len(days)+1)
	inserted = append(inserted, days[:position]...)
	inserted = append(inserted, day)
	inserted = append(inserted, days[position:]...)
	return inserted
}

// upsertEntry 返回把一条记录放进分组后的新切片：同 ID 的旧记录先移除，
// 再按日期分组、同一天按写入时刻从早到晚插入。
//
// 参数 days 是当前分组；entry 是要放入的记录。
func upsertEntry(days []Day, entry Entry) []Day {
	without := make([]Day, 0, len(days)+1)
	for _, day := range days {
		entries := make([]Entry, 0, len(day.Entries))
		for _, existing := range day.Entries {
			if existing.ID != entry.ID {
				entries = append(entries, existing)
			}
		}
		without = append(without, Day{Date: day.Date, Entries: entries})
	}

	position := dayIndex(without, entry.Date)
	if position < 0 {
		return insertDay(without, Day{Date: entry.Date, Entries: []Entry{entry}})
	}
	day := without[position]
	insertAt := len(day.Entries)
	for index := range day.Entries {
		if day.Entries[index].CreatedAt.After(entry.CreatedAt) {
			insertAt = index
			break
		}
	}
	entries := make([]Entry, 0, len(day.Entries)+1)
	entries = append(entries, day.Entries[:insertAt]...)
	entries = append(entries, entry)
	entries = append(entries, day.Entries[insertAt:]...)
	day.Entries = entries
	without[position] = day
	return without
}

// streakCount 计算连续记录的天数：今天还没写不算断，从昨天往前数。
//
// 参数 written 是有记录的日期集合；today 是今天的 "2006-01-02"。
func streakCount(written map[string]bool, today string) int {
	day, err := utils.ParseDate(today)
	if err != nil {
		return 0
	}
	if !written[today] {
		day = day.AddDate(0, 0, -1)
	}
	count := 0
	for ; count < 3650; count++ {
		if !written[day.Format(utils.DateLayout)] {
			break
		}
		day = day.AddDate(0, 0, -1)
	}
	return count
}

// assignPoints 给编辑器拆出的要点生成 ID，并把旧记录里同名要点的 ID 与
// 「已复习」状态带过去，避免编辑一次就丢勾。
//
// 参数 points 是 ParsePoints 拆出的新要点；previous 是被编辑记录原来的要点，
// 新增记录时传 nil。
func assignPoints(points []Point, previous []Point) []Point {
	byText := make(map[string]Point, len(previous))
	for _, point := range previous {
		byText[point.Text] = point
	}
	assigned := make([]Point, len(points))
	for index, point := range points {
		if old, ok := byText[point.Text]; ok {
			assigned[index] = Point{ID: old.ID, Text: point.Text, Done: old.Done}
			delete(byText, point.Text)
			continue
		}
		assigned[index] = Point{ID: utils.NewID(), Text: point.Text}
	}
	return assigned
}
