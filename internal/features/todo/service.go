package todo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/clock"
	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/ui"
)

// Service 是待办功能的业务状态与用例。
//
// 界面只通过它读写待办：它持有内存里的待办列表与输入状态（信号），写操作
// 同步写库；写库失败时保持内存不变，并通过 feedback 提示用户。本层不画
// 界面，也不关心文案的展示位置。
type Service struct {
	// repo 是待办仓库，构造后不再替换。
	repo Repository
	// clk 提供“今天”与“现在”，用于创建时间、完成时间与跨零点。
	clk *clock.Clock
	// fb 是全局提示与确认框中心。
	fb *feedback.Center

	// todos 是全部待办（内存副本，已按 Sort 排好序）。
	todos *ui.Signal[[]Todo]
	// filter 是列表当前的筛选条件。
	filter *ui.Signal[Filter]
	// draft 是新待办的标题输入。
	draft *ui.Signal[string]
	// dueOn 是新待办的截止日期 "2006-01-02"，空表示不设。
	dueOn *ui.Signal[string]
	// priority 是新待办的重要级。
	priority *ui.Signal[Priority]
	// focusInput 置真时页面把焦点送回新待办输入框，随后自己复位。
	focusInput *ui.Signal[bool]
	// dueCalendar 是截止日期日历当前显示的月份，供弹层里的月历使用。
	dueCalendar *ui.Signal[time.Time]
}

// New 创建待办服务，并同步从仓库读出全部待办。
//
// 参数 repo 是待办仓库；参数 clk 提供“今天”和“现在”；参数 fb 用于提示与
// 确认框。读库失败时返回错误，调用方应提示用户后不再渲染待办内容。
func New(repo Repository, clk *clock.Clock, fb *feedback.Center) (*Service, error) {
	if repo == nil {
		return nil, errors.New("待办仓库为空")
	}
	if clk == nil {
		return nil, errors.New("待办时钟为空")
	}
	if fb == nil {
		return nil, errors.New("待办反馈中心为空")
	}
	todos, err := repo.All(context.Background())
	if err != nil {
		return nil, fmt.Errorf("读取待办: %w", err)
	}
	Sort(todos)

	// 日历游标从「今天」所在月份开始，翻月由页面通过 DueCalendar 改写。
	calendarMonth := time.Now()
	if today, parseErr := utils.ParseDate(clk.Today.Peek()); parseErr == nil {
		calendarMonth = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)
	}
	return &Service{
		repo: repo,
		clk:  clk,
		fb:   fb,
		// 切片不能用 == 比较，用 NewSignalFunc 且不给 equal：每次 Set 都通知界面。
		todos:       ui.NewSignalFunc(todos, nil),
		filter:      ui.NewSignal(FilterAll),
		draft:       ui.NewSignal(""),
		dueOn:       ui.NewSignal(""),
		priority:    ui.NewSignal(PriorityNone),
		focusInput:  ui.NewSignal(false),
		dueCalendar: ui.NewSignal(calendarMonth),
	}, nil
}

// Todos 返回全部待办的信号，已按 Sort 排好序。
func (service *Service) Todos() *ui.Signal[[]Todo] {
	return service.todos
}

// Filter 返回列表筛选条件的信号。
func (service *Service) Filter() *ui.Signal[Filter] {
	return service.filter
}

// Draft 返回新待办标题输入的信号。
func (service *Service) Draft() *ui.Signal[string] {
	return service.draft
}

// DueOn 返回新待办截止日期的信号，格式 "2006-01-02"，空字符串表示不设。
func (service *Service) DueOn() *ui.Signal[string] {
	return service.dueOn
}

// Priority 返回新待办重要级的信号。
func (service *Service) Priority() *ui.Signal[Priority] {
	return service.priority
}

// FocusInput 返回「把焦点送回新待办输入框」的信号。
//
// workspace 切换到待办页时把它置真；页面监听后在输入框上调用 Focus，随后
// 把它复位，避免下次进入页面时误抢焦点。
func (service *Service) FocusInput() *ui.Signal[bool] {
	return service.focusInput
}

// DueCalendar 返回截止日期弹层里月历的游标信号，值是当月 1 号。
//
// 弹层打开时页面把它对到已选日期或本月；翻月只改这个信号，点具体某天才
// 通过 SetDue 选定日期。
func (service *Service) DueCalendar() *ui.Signal[time.Time] {
	return service.dueCalendar
}

// Today 返回应用时钟里的今天，格式 "2006-01-02"。
//
// 页面在绑定里读它：跨零点时截止状态与截止文案会跟着刷新。
func (service *Service) Today() string {
	return service.clk.Today.Get()
}

// Visible 返回当前筛选条件下要显示的待办，保持 Todos 的排序。
func (service *Service) Visible() []Todo {
	return Visible(service.todos.Get(), service.filter.Get())
}

// Progress 返回全部待办的已完成数与总数。
func (service *Service) Progress() (done, total int) {
	return Progress(service.todos.Get())
}

// DueSoon 返回需要尽快关注的待办。
//
// 参数 today 是今天的日期 "2006-01-02"，由调用方从 clock.Today 传入，便于
// 测试与跨零点后的刷新。
func (service *Service) DueSoon(today string) []Todo {
	return DueSoon(service.todos.Get(), today)
}

// ByID 按 ID 查找一条待办。
//
// 参数 id 是待办主键；第二个返回值表示是否找到。
func (service *Service) ByID(id string) (Todo, bool) {
	for _, item := range service.todos.Get() {
		if item.ID == id {
			return item, true
		}
	}
	return Todo{}, false
}

// Add 用输入信号里的内容新增一条待办。
//
// 标题去掉首尾空白后为空时什么都不做；保存成功后清空标题、截止日期与重要级，
// 并提示“已记录”。校验或写库失败时通过 feedback 提示错误，输入保持原样。
func (service *Service) Add() {
	title := strings.TrimSpace(service.draft.Peek())
	if title == "" {
		return
	}
	item := Todo{
		ID:        utils.NewID(),
		Title:     title,
		Priority:  normalizedPriority(service.priority.Peek()),
		DueOn:     service.dueOn.Peek(),
		CreatedAt: service.now(),
	}
	if !service.Save(item) {
		return
	}
	service.draft.Set("")
	service.dueOn.Set("")
	service.priority.Set(PriorityNone)
	service.fb.Success(locales.ToastRecorded(), "")
	service.focusInput.Set(true)
}

// Toggle 把 id 对应的待办设为完成或未完成。
//
// 参数 id 是待办主键；参数 done 为 true 表示完成（记录完成时刻），false 表示
// 取消完成（清空完成时刻）。找不到或不改变状态时不写库。
func (service *Service) Toggle(id string, done bool) {
	item, found := service.ByID(id)
	if !found || item.Done == done {
		return
	}
	item.Done = done
	if done {
		item.DoneAt = service.now()
	} else {
		item.DoneAt = time.Time{}
	}
	service.Save(item)
}

// SetPriority 修改 id 对应待办的重要级。
//
// 参数 id 是待办主键；参数 priority 是新的重要级，未定义的值按 PriorityNone
// 保存。找不到或值没有变化时不写库。
func (service *Service) SetPriority(id string, priority Priority) {
	item, found := service.ByID(id)
	if !found {
		return
	}
	priority = normalizedPriority(priority)
	if item.Priority == priority {
		return
	}
	item.Priority = priority
	service.Save(item)
}

// Save 新增或覆盖一条待办，成功返回 true。
//
// 参数 todo 是要保存的待办：ID 为空时自动生成，标题去掉首尾空白后不能为空，
// DueOn 为空或 "2006-01-02" 格式，未定义的重要级按 PriorityNone 处理。
// CreatedAt 为零时取当前时刻；完成但没有完成时刻时补上当前时刻，未完成时
// 清空完成时刻。写库成功后更新内存并重新排序；失败时提示错误且内存不变。
func (service *Service) Save(item Todo) bool {
	if item.ID == "" {
		item.ID = utils.NewID()
	}
	item.Title = strings.TrimSpace(item.Title)
	if item.Title == "" {
		service.fb.Error(locales.TodoSaveFailed(), locales.TodoTitleRequired())
		return false
	}
	item.Priority = normalizedPriority(item.Priority)
	item.DueOn = strings.TrimSpace(item.DueOn)
	if item.DueOn != "" {
		dueDate, err := utils.ParseDate(item.DueOn)
		if err != nil {
			service.fb.Error(locales.TodoSaveFailed(), locales.CommonInvalidDate(item.DueOn))
			return false
		}
		item.DueOn = dueDate.Format(utils.DateLayout)
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = service.now()
	}
	if item.Done {
		if item.DoneAt.IsZero() {
			item.DoneAt = service.now()
		}
	} else {
		item.DoneAt = time.Time{}
	}
	if err := service.repo.Save(context.Background(), item); err != nil {
		service.fb.Error(locales.TodoSaveFailed(), err.Error())
		return false
	}
	updated := upsertTodo(service.todos.Peek(), item)
	Sort(updated)
	service.todos.Set(updated)
	return true
}

// Delete 删除 id 对应的待办，并给一次撤销机会。
//
// 参数 id 是待办主键。删除立即生效；用户在提示里点“撤销”会按删除前的内容
// 恢复这条待办。写库失败时提示错误且内存不变。
func (service *Service) Delete(id string) {
	item, found := service.ByID(id)
	if !found {
		return
	}
	if err := service.repo.Delete(context.Background(), id); err != nil {
		service.fb.Error(locales.TodoDeleteFailed(), err.Error())
		return
	}
	service.todos.Set(removeTodo(service.todos.Peek(), id))
	service.fb.Undo(locales.ToastDeleted(item.Title), locales.CommonUndo(), func() {
		service.Save(item)
	})
}

// AskDelete 弹出确认框，用户确认后删除 id 对应的待办。
//
// 参数 id 是待办主键。确认框由 feedback.Center 全局渲染，删除本身走 Delete，
// 因此仍然带撤销。
func (service *Service) AskDelete(id string) {
	item, found := service.ByID(id)
	if !found {
		return
	}
	service.fb.Ask(feedback.Request{
		Title:        locales.TodoDelete(),
		Message:      item.Title,
		ConfirmLabel: locales.CommonDelete(),
		CancelLabel:  locales.CommonCancel(),
		Danger:       true,
		OnConfirm: func() {
			service.Delete(id)
		},
	})
}

// ClearDone 删除全部已完成的待办，并给一次撤销机会。
//
// 没有已完成的待办时什么都不做。删除在一个事务里完成；用户点“撤销”会把
// 这批待办逐条恢复。
func (service *Service) ClearDone() {
	todos := service.todos.Peek()
	completed := make([]Todo, 0, len(todos))
	ids := make([]string, 0, len(todos))
	kept := make([]Todo, 0, len(todos))
	for _, item := range todos {
		if item.Done {
			completed = append(completed, item)
			ids = append(ids, item.ID)
			continue
		}
		kept = append(kept, item)
	}
	if len(completed) == 0 {
		return
	}
	if err := service.repo.DeleteMany(context.Background(), ids); err != nil {
		service.fb.Error(locales.TodoDeleteFailed(), err.Error())
		return
	}
	service.todos.Set(kept)
	service.fb.Undo(locales.TodoClearedCompleted(len(completed)), locales.CommonUndo(), func() {
		for _, item := range completed {
			if !service.Save(item) {
				return
			}
		}
	})
}

// SetDue 设置新待办的截止日期。
//
// 参数 date 是 "2006-01-02" 格式的日期；空字符串表示清除截止日期。日期
// 不合法时忽略本次设置并通过 feedback 提示错误。
func (service *Service) SetDue(date string) {
	date = strings.TrimSpace(date)
	if date == "" {
		service.dueOn.Set("")
		return
	}
	parsed, err := utils.ParseDate(date)
	if err != nil {
		service.fb.Error(locales.FieldDueDate(), locales.CommonInvalidDate(date))
		return
	}
	service.dueOn.Set(parsed.Format(utils.DateLayout))
	// 日历游标跟到选中的月份，下次打开弹层时直接显示那一月。
	service.dueCalendar.Set(time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.Local))
}

// now 返回时钟里的当前时刻。
//
// 用信号里的时刻而不是 time.Now：同一次操作里的创建/完成时间保持一致，
// 测试时也可以传一个固定时钟。
func (service *Service) now() time.Time {
	return service.clk.Now.Peek()
}

// upsertTodo 返回把 item 并入 items 后的新切片：ID 已存在时原位替换，否则
// 追加到末尾。不修改传入的切片，避免旧信号值被原地改动。
func upsertTodo(items []Todo, item Todo) []Todo {
	updated := make([]Todo, len(items), len(items)+1)
	copy(updated, items)
	for index := range updated {
		if updated[index].ID == item.ID {
			updated[index] = item
			return updated
		}
	}
	return append(updated, item)
}

// removeTodo 返回删掉 id 对应待办后的新切片。
func removeTodo(items []Todo, id string) []Todo {
	kept := make([]Todo, 0, len(items))
	for _, item := range items {
		if item.ID != id {
			kept = append(kept, item)
		}
	}
	return kept
}
