package journal

import (
	"context"
	"fmt"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/clock"
	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/ui"
)

// Editor 是「写随笔」对话框的草稿状态，由页面绑定、由服务读写。
type Editor struct {
	// Open 表示对话框是否打开。
	Open *ui.Signal[bool]
	// Date 是这条随笔归属的日期。
	Date *ui.Signal[time.Time]
	// ID 是正在编辑的随笔 ID；空字符串表示新增。
	ID string
	// Content 是正文草稿。
	Content *ui.Signal[string]
	// Err 是校验或保存失败时的提示；空字符串表示没有错误。
	Err *ui.Signal[string]
}

// Service 是随笔功能对页面暴露的接口：持有内存里的随笔列表与编辑器草稿，
// 读写都经过 Repository，界面只通过信号与这些方法工作。
type Service struct {
	// repo 是随笔的持久化仓库。
	repo Repository
	// clock 提供应用统一的「今天」与「现在」。
	clock *clock.Clock
	// feedback 是全局提示与确认框中心。
	feedback *feedback.Center
	// entries 是全部随笔，按日期与写入时刻倒序。
	entries *ui.Signal[[]Entry]
	// query 是随笔页的搜索词。
	query *ui.Signal[string]
	// editor 是编辑器草稿。
	editor Editor
}

// New 创建随笔服务，并在构造时同步读出全部随笔。
//
// 参数 repo 是随笔仓库；clk 是应用时钟，用于「今天」的统计与新建随笔的默认日期；
// fb 是全局反馈中心，保存、删除的提示都交给它。
func New(repo Repository, clk *clock.Clock, fb *feedback.Center) (*Service, error) {
	entries, err := repo.All(context.Background())
	if err != nil {
		return nil, fmt.Errorf("加载随笔: %w", err)
	}
	SortEntries(entries)

	now := clk.Now.Peek()
	return &Service{
		repo:     repo,
		clock:    clk,
		feedback: fb,
		// 切片不能用 == 比较：传 nil 让每次 Set 都通知界面重画列表。
		entries: ui.NewSignalFunc(entries, nil),
		query:   ui.NewSignal(""),
		editor: Editor{
			Open:    ui.NewSignal(false),
			Date:    ui.NewSignal(now),
			Content: ui.NewSignal(""),
			Err:     ui.NewSignal(""),
		},
	}, nil
}

// Entries 返回全部随笔的信号：按日期倒序，同一天按写入时刻倒序。
func (s *Service) Entries() *ui.Signal[[]Entry] {
	return s.entries
}

// Query 返回随笔页搜索词的信号。
func (s *Service) Query() *ui.Signal[string] {
	return s.query
}

// Filtered 返回按搜索词筛选后的随笔，顺序与 Entries 一致；搜索词为空时返回全部。
//
// 正文或显示日期包含搜索词（大小写不敏感）的随笔算命中。应在绑定或记忆值里调用：
// 它读 Query 与 Entries，会跟着两者变。
func (s *Service) Filtered() []Entry {
	query := strings.TrimSpace(s.query.Get())
	entries := s.entries.Get()
	if query == "" {
		return entries
	}

	filtered := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if utils.QueryHit(entry.Content, query) || utils.QueryHit(utils.DisplayDate(entry.Date), query) {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

// Count 返回随笔总数；应在绑定或记忆值里调用，它读 Entries。
func (s *Service) Count() int {
	return len(s.entries.Get())
}

// TodayCount 返回今天写的随笔条数；应在绑定或记忆值里调用，它读 Entries 与 Today。
func (s *Service) TodayCount() int {
	today := s.clock.Today.Get()
	count := 0
	for _, entry := range s.entries.Get() {
		if entry.Date == today {
			count++
		}
	}
	return count
}

// Editor 返回编辑器草稿，页面绑定它的信号来画对话框。
func (s *Service) Editor() *Editor {
	return &s.editor
}

// OpenEditor 打开随笔编辑器并载入草稿。
//
// 参数 date 是新建随笔的默认日期，格式 2006-01-02，为空或非法时用今天；
// id 为空表示新增，否则载入这条随笔已有的正文与日期供修改，找不到时按新增处理。
//
// 先填好草稿再打开弹层：弹层的内容在打开时构建一次，标题「新增/编辑」与
// 删除按钮都按当时的 ID 决定，打开之后才改 ID 会让它们停在旧状态。
func (s *Service) OpenEditor(date, id string) {
	editor := &s.editor
	editor.ID = id
	editor.Err.Set("")
	editor.Content.Set("")

	day := utils.MustDate(date)
	if day.IsZero() {
		day = s.today()
	}
	editor.Date.Set(day)

	if id != "" {
		if entry, ok := s.entryByID(id); ok {
			editor.Content.Set(entry.Content)
			if entryDay := utils.MustDate(entry.Date); !entryDay.IsZero() {
				editor.Date.Set(entryDay)
			}
		}
	}

	editor.Open.Set(true)
}

// SaveEditor 校验编辑器草稿并写入仓库；成功后关闭对话框、刷新列表并提示已保存。
//
// 正文去掉首尾空白后为空时不写库，错误显示在 Editor.Err 里；写库失败时
// 弹错误提示并保持列表不变。
func (s *Service) SaveEditor() {
	editor := &s.editor
	editor.Err.Set("")

	content := strings.TrimSpace(editor.Content.Peek())
	if content == "" {
		editor.Err.Set(locales.ErrorWriteSomething())
		return
	}

	day := editor.Date.Peek()
	if day.IsZero() {
		day = s.today()
	}
	entry := Entry{
		ID:      editor.ID,
		Date:    day.Format(utils.DateLayout),
		Content: content,
	}
	if entry.ID == "" {
		entry.ID = utils.NewID()
		entry.CreatedAt = time.Now()
	} else if existing, ok := s.entryByID(entry.ID); ok {
		entry.CreatedAt = existing.CreatedAt
	} else {
		entry.CreatedAt = time.Now()
	}

	if err := s.repo.Save(context.Background(), entry); err != nil {
		s.feedback.Error(locales.ErrorSaveFailed(), err.Error())
		editor.Err.Set(locales.ErrorSaveFailed())
		return
	}

	s.putEntry(entry)
	editor.Open.Set(false)
	s.feedback.Success(locales.CommonSaved(), locales.JournalTitleWith(utils.DisplayDate(entry.Date)))
}

// AskDelete 弹出确认框删除一条随笔；确认后删除并给一次撤销机会，撤销时重新写库。
//
// 参数 id 是要删除的随笔 ID；找不到这条随笔时什么也不做。
func (s *Service) AskDelete(id string) {
	entry, ok := s.entryByID(id)
	if !ok {
		return
	}

	summary := entry.Summary()
	if summary == "" {
		summary = utils.DisplayDate(entry.Date)
	}
	s.feedback.Ask(feedback.Request{
		Title:        locales.JournalDeleteConfirm(),
		Message:      locales.JournalDeleteMessage(summary),
		ConfirmLabel: locales.CommonDelete(),
		CancelLabel:  locales.CommonCancel(),
		Danger:       true,
		OnConfirm:    func() { s.deleteEntry(id) },
	})
}

// deleteEntry 删除一条随笔并同步内存列表；成功后排一条带撤销按钮的提示。
//
// 参数 id 是要删除的随笔 ID。
func (s *Service) deleteEntry(id string) {
	entry, ok := s.entryByID(id)
	if !ok {
		return
	}
	if err := s.repo.Delete(context.Background(), id); err != nil {
		s.feedback.Error(locales.JournalDeleteFailed(), err.Error())
		return
	}

	s.removeEntry(id)
	s.feedback.Undo(locales.JournalDeleted(), locales.CommonUndo(), func() {
		if err := s.repo.Save(context.Background(), entry); err != nil {
			s.feedback.Error(locales.JournalRestoreFailed(), err.Error())
			return
		}
		s.putEntry(entry)
	})
}

// entryByID 在内存列表里按 ID 找一条随笔。
//
// 参数 id 是随笔 ID；返回找到的随笔与是否找到。
func (s *Service) entryByID(id string) (Entry, bool) {
	for _, entry := range s.entries.Peek() {
		if entry.ID == id {
			return entry, true
		}
	}
	return Entry{}, false
}

// putEntry 把一条随笔放进内存列表：同 ID 覆盖，否则追加，然后按统一顺序重排。
//
// 参数 entry 是已经成功写入仓库的随笔。
func (s *Service) putEntry(entry Entry) {
	current := s.entries.Peek()
	entries := make([]Entry, 0, len(current)+1)
	replaced := false
	for _, item := range current {
		if item.ID == entry.ID {
			entries = append(entries, entry)
			replaced = true
			continue
		}
		entries = append(entries, item)
	}
	if !replaced {
		entries = append(entries, entry)
	}
	SortEntries(entries)
	s.entries.Set(entries)
}

// removeEntry 从内存列表里移除指定 ID 的随笔。
//
// 参数 id 是要移除的随笔 ID。
func (s *Service) removeEntry(id string) {
	current := s.entries.Peek()
	entries := make([]Entry, 0, len(current))
	for _, entry := range current {
		if entry.ID != id {
			entries = append(entries, entry)
		}
	}
	s.entries.Set(entries)
}

// today 返回应用时钟里的今天；时钟值解析失败时退回系统当前日期。
func (s *Service) today() time.Time {
	if day, err := utils.ParseDate(s.clock.Today.Peek()); err == nil {
		return day
	}
	return time.Now()
}
