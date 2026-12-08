package app

import (
	"sort"
	"strings"
	"time"

	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"
)

// 待办的动作：添加、勾选、删除、清除已完成与截止日期。
//
// 待办与学记是两套数据：这里的写入不会碰 Days。

// SaveTodo 写入或更新一条待办，并同步内存里的副本。
//
// 返回是否写入成功；失败时会弹一条错误提示。
func (a *App) SaveTodo(todo todo.Todo) bool {
	if err := a.Store.SaveTodo(todo); err != nil {
		a.ToastError(locales.TodoSaveFailed(), err.Error())
		return false
	}
	todos := a.Todos.Peek()
	if i := a.TodoIndex(todo.ID); i >= 0 {
		todos[i] = todo
	} else {
		todos = append(todos, todo)
	}
	a.Todos.Set(todos)
	a.SortTodos()
	return true
}

// DeleteTodoRow 从数据库与内存里删掉一条待办。
func (a *App) DeleteTodoRow(id string) bool {
	if err := a.Store.DeleteTodo(id); err != nil {
		a.ToastError(locales.TodoDeleteFailed(), err.Error())
		return false
	}
	todos := a.Todos.Peek()
	for i := range todos {
		if todos[i].ID == id {
			a.Todos.Set(append(todos[:i:i], todos[i+1:]...))
			return true
		}
	}
	return true
}

// TodoByID 返回一条待办，并跟随数据变化（给界面用）。
func (a *App) TodoByID(id string) (todo.Todo, bool) {
	for _, t := range a.Todos.Get() {
		if t.ID == id {
			return t, true
		}
	}
	return todo.Todo{}, false
}

// TodoIndex 返回某条待办在 Todos 里的下标。
func (a *App) TodoIndex(id string) int {
	todos := a.Todos.Peek()
	for i := range todos {
		if todos[i].ID == id {
			return i
		}
	}
	return -1
}

// SortTodos 保持与数据库一致的顺序：未完成在前，按截止日期与创建时间。
func (a *App) SortTodos() {
	todos := a.Todos.Peek()
	sort.SliceStable(todos, func(i, j int) bool {
		x, y := todos[i], todos[j]
		if x.Done != y.Done {
			return !x.Done
		}
		if x.Due != y.Due {
			if x.Due == "" {
				return false
			}
			if y.Due == "" {
				return true
			}
			return x.Due < y.Due
		}
		return x.Created > y.Created
	})
	a.Todos.Set(todos)
}

// VisibleTodos 按当前筛选返回要显示的待办。
//
// 在绑定或记忆值里调用：它读 Todos 与 TodoFilter，会跟着两者变。
func (a *App) VisibleTodos() []todo.Todo {
	filter := a.TodoFilter.Get()
	todos := a.Todos.Get()
	out := make([]todo.Todo, 0, len(todos))
	for _, todo := range todos {
		switch filter {
		case 1:
			if todo.Done {
				continue
			}
		case 2:
			if !todo.Done {
				continue
			}
		}
		out = append(out, todo)
	}
	return out
}

// SetDue 把新待办的截止日期设为今天之后 n 天，并关闭弹层。
func (a *App) SetDue(n int) {
	a.TodoDue.Set(utils.MustDate(utils.DayAfter(a.Today.Peek(), n)))
	a.DuePicker.Set(false)
	a.FocusInput.Set(true)
}

// SetWeekend 把截止日期设为本周日（已经是周日就今天）。
func (a *App) SetWeekend() {
	now := utils.MustDate(a.Today.Peek())
	offset := (7 - int(now.Weekday())) % 7
	a.TodoDue.Set(now.AddDate(0, 0, offset))
	a.DuePicker.Set(false)
	a.FocusInput.Set(true)
}

// ClearDue 清掉新待办的截止日期。
func (a *App) ClearDue() {
	a.TodoDue.Set(time.Time{})
	a.DuePicker.Set(false)
	a.FocusInput.Set(true)
}

// AddTodo 把输入框里的内容加成一条待办。
func (a *App) AddTodo() {
	text := strings.TrimSpace(a.TodoDraft.Peek())
	if text == "" {
		return
	}
	todo := todo.Todo{
		ID:      utils.NewID(),
		Text:    text,
		Created: a.Today.Peek(),
		At:      time.Now().Format("15:04"),
	}
	if due := a.TodoDue.Peek(); !due.IsZero() {
		todo.Due = due.Format(utils.DateLayout)
	}
	if !a.SaveTodo(todo) {
		return
	}
	a.TodoDraft.Set("")
	a.TodoDue.Set(time.Time{})
	a.FocusInput.Set(true)
}

// DeleteTodo 删除一条待办，并给一次撤销的机会。
func (a *App) DeleteTodo(id string) {
	idx := a.TodoIndex(id)
	if idx < 0 {
		return
	}
	backup := a.Todos.Peek()[idx]
	if !a.DeleteTodoRow(id) {
		return
	}
	a.ToastUndo(locales.ToastDeleted(backup.Text), locales.CommonUndo(), func() {
		a.SaveTodo(backup)
	})
}

// ClearDone 移除已完成的待办，并给一次撤销的机会。
func (a *App) ClearDone() {
	var backup []todo.Todo
	kept := make([]todo.Todo, 0, len(a.Todos.Peek()))
	for _, todo := range a.Todos.Peek() {
		if todo.Done {
			backup = append(backup, todo)
			continue
		}
		kept = append(kept, todo)
	}
	if len(backup) == 0 {
		return
	}
	for _, todo := range backup {
		if !a.DeleteTodoRow(todo.ID) {
			return
		}
	}
	a.Todos.Set(kept)
	a.ToastUndo(locales.TodoClearedCompleted(len(backup)), locales.CommonUndo(), func() {
		for _, todo := range backup {
			a.SaveTodo(todo)
		}
	})
}

// ToggleDuePicker 打开或关闭截止日期弹层，并把日历游标对到已选日期。
func (a *App) ToggleDuePicker() {
	open := !a.DuePicker.Peek()
	a.DuePicker.Set(open)
	if !open {
		return
	}
	if due := a.TodoDue.Peek(); due.IsZero() {
		a.CalView.Set(utils.MustDate(a.Today.Peek()))
	} else {
		a.CalView.Set(due)
	}
}
