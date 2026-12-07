package app

import (
	"path/filepath"
	"testing"

	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/store"
)

// newTestApp 返回一个空的 App（只有今天这一天）与它的数据库。
func newTestApp(t *testing.T) *App {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), store.FileName))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	st := model.DefaultSettings()
	st.Onboarded = true
	if err := s.SaveSettings(st); err != nil {
		t.Fatal(err)
	}
	a, err := New(s)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

// addEntry 用编辑器写入一条记录，返回它的 ID。
func addEntry(t *testing.T, a *App, subject, points string) string {
	t.Helper()
	today := a.Today.Peek()
	a.OpenEditor(today, "")
	a.Editor.Subject.Set(subject)
	a.Editor.Points.Set(points)
	a.SaveEditor()
	if len(a.Day(today).Entries) == 0 {
		t.Fatalf("没有写入记录，Err=%q", a.Editor.Err.Peek())
	}
	day := a.Day(today)
	return day.Entries[len(day.Entries)-1].ID
}

// TestSaveEditor 检查校验与落库：没科目、没要点都不该存。
func TestSaveEditor(t *testing.T) {
	a := newTestApp(t)

	a.OpenEditor(a.Today.Peek(), "")
	a.SaveEditor()
	if a.Editor.Err.Peek() == "" || !a.Editor.Open.Peek() {
		t.Fatalf("空表单应该校验失败并保持打开")
	}

	a.Editor.Subject.Set("数据结构")
	a.SaveEditor()
	if a.Editor.Err.Peek() == "" {
		t.Fatalf("没有要点和备注时应该校验失败")
	}

	a.Editor.Points.Set("- 图的基本概念\n邻接矩阵")
	a.SaveEditor()
	if a.Editor.Open.Peek() || a.Editor.Err.Peek() != "" {
		t.Fatalf("有效内容应该保存成功: open=%v err=%q", a.Editor.Open.Peek(), a.Editor.Err.Peek())
	}
	day := a.Day(a.Today.Peek())
	if len(day.Entries) != 1 || len(day.Entries[0].Points) != 2 {
		t.Fatalf("落库结果 = %+v", day.Entries)
	}
	if day.Entries[0].Points[0].Text != "图的基本概念" {
		t.Errorf("开头的「- 」应该被去掉: %q", day.Entries[0].Points[0].Text)
	}

	// 重新打开数据库确认真的写进去了。
	reopened, err := store.Open(a.Store.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	days, _ := reopened.Days()
	if len(days) != 1 || len(days[0].Entries[0].Points) != 2 {
		t.Fatalf("数据库里 = %+v", days)
	}
}

// TestSubjectFilterAndSearch 检查科目筛选与搜索的叠加。
func TestSubjectFilterAndSearch(t *testing.T) {
	a := newTestApp(t)
	addEntry(t, a, "数据结构", "图的基本概念\n邻接矩阵")
	addEntry(t, a, "计算机组成原理", "虚拟存储器")

	today := a.Today.Peek()
	if got := len(a.VisibleDays()); got != 1 {
		t.Fatalf("今天应该有 1 天, 得到 %d", got)
	}

	a.SubjectFilter.Set("数据结构")
	shown := a.VisibleDayOf(today).Entries
	if len(shown) != 1 || shown[0].Subject != "数据结构" {
		t.Fatalf("科目筛选后应只剩数据结构: %+v", shown)
	}

	// 搜索词和科目叠加：换个科目就不该命中。
	a.Query.Set("邻接矩阵")
	if got := len(a.VisibleDayOf(today).Entries); got != 1 {
		t.Errorf("数据结构 + 邻接矩阵 应命中 1 条, 得到 %d", got)
	}
	a.SubjectFilter.Set("计算机组成原理")
	if got := len(a.VisibleDays()); got != 0 {
		t.Errorf("计组 + 邻接矩阵 不该命中, 得到 %d 天", got)
	}
}

// TestDeleteAndUndo 检查删除一条记录后能撤销回来。
func TestDeleteAndUndo(t *testing.T) {
	a := newTestApp(t)
	today := a.Today.Peek()
	id := addEntry(t, a, "数据结构", "图的基本概念")

	a.DeleteEntry(today, id)
	if len(a.Day(today).Entries) != 0 {
		t.Fatalf("删除后还有记录")
	}

	// 取走提示里的撤销动作并执行。
	var undo func()
	for _, toast := range a.TakeToasts() {
		if toast.OnAct != nil {
			undo = toast.OnAct
		}
	}
	if undo == nil {
		t.Fatalf("没有可撤销的提示")
	}
	undo()
	if len(a.Day(today).Entries) != 1 {
		t.Fatalf("撤销后应该恢复 1 条")
	}
}

// TestTodoFlow 检查待办的添加、勾选、删除与撤销。
func TestTodoFlow(t *testing.T) {
	a := newTestApp(t)

	a.TodoDraft.Set("复习 B 树")
	a.SetDue(1) // 明天
	a.AddTodo()
	if len(a.Todos.Peek()) != 1 {
		t.Fatalf("待办数 = %d", len(a.Todos.Peek()))
	}
	todo := a.Todos.Peek()[0]
	if todo.Text != "复习 B 树" || todo.Due != model.DayAfter(a.Today.Peek(), 1) {
		t.Fatalf("新待办 = %+v", todo)
	}
	if a.TodoDraft.Peek() != "" || !a.TodoDue.Peek().IsZero() {
		t.Errorf("添加后输入框与截止日期都应清空")
	}

	todo.Done = true
	a.SaveTodo(todo)
	if !a.Todos.Peek()[0].Done {
		t.Errorf("勾选没有写回")
	}

	a.DeleteTodo(todo.ID)
	if len(a.Todos.Peek()) != 0 {
		t.Fatalf("删除后还有待办")
	}
	toasts := a.TakeToasts()
	if len(toasts) == 0 || toasts[len(toasts)-1].OnAct == nil {
		t.Fatalf("删除后应该有撤销提示")
	}
	toasts[len(toasts)-1].OnAct()
	if len(a.Todos.Peek()) != 1 || !a.Todos.Peek()[0].Done {
		t.Errorf("撤销后 = %+v", a.Todos.Peek())
	}
}

// TestTodoRowsFilter 检查「进行中 / 已完成」的筛选。
func TestTodoRowsFilter(t *testing.T) {
	a := newTestApp(t)
	a.Todos.Set([]model.Todo{{ID: "a", Text: "没做的"}, {ID: "b", Text: "做完的", Done: true}})

	a.TodoFilter.Set(0)
	if got := len(a.VisibleTodos()); got != 2 {
		t.Errorf("全部 = %d", got)
	}
	a.TodoFilter.Set(1)
	if rows := a.VisibleTodos(); len(rows) != 1 || rows[0].ID != "a" {
		t.Errorf("进行中 = %v", rows)
	}
	a.TodoFilter.Set(2)
	if rows := a.VisibleTodos(); len(rows) != 1 || rows[0].ID != "b" {
		t.Errorf("已完成 = %v", rows)
	}
}

// TestAutoBackup 检查启动备份：每天一份，可在设置里关掉。
func TestAutoBackup(t *testing.T) {
	a := newTestApp(t)
	addEntry(t, a, "数据结构", "图")

	a.AutoBackup()
	info, ok := store.LatestBackup(a.BackupDir())
	if !ok || info.Name == "" {
		t.Fatalf("没有生成备份")
	}

	// 再跑一次：今天已经备份过，不该多出一份。
	a.AutoBackup()
	again, _ := store.LatestBackup(a.BackupDir())
	if again.Name != info.Name {
		t.Errorf("同一天备份了两次: %q → %q", info.Name, again.Name)
	}

	// 关掉开关就不再备份。
	st := a.Settings.Peek()
	st.AutoBackup = false
	a.Settings.Set(st)
	a.AutoBackup()
	last, _ := store.LatestBackup(a.BackupDir())
	if last.Name != info.Name {
		t.Errorf("关掉开关后仍然备份了")
	}
}

// TestSettingsAndOnboarding 检查称呼引导与外观设置的落库。
func TestSettingsAndOnboarding(t *testing.T) {
	a := newTestApp(t)
	a.Onboarding.Open.Set(true)

	a.FinishOnboarding()
	if a.Onboarding.Err.Peek() == "" {
		t.Errorf("空称呼应该提示错误")
	}

	a.Onboarding.Name.Set("小明")
	a.FinishOnboarding()
	if st := a.Settings.Peek(); st.UserName != "小明" || !st.Onboarded {
		t.Errorf("设置 = %+v", st)
	}

	a.SetTheme(model.ThemeLight)
	st, err := a.Store.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if st.Theme != model.ThemeLight {
		t.Errorf("外观没有落库: %+v", st)
	}
}

// TestStreak 检查连续记录：今天没写不算断。
func TestStreak(t *testing.T) {
	a := newTestApp(t)
	today := model.MustDate(a.Today.Peek())
	for i := 1; i <= 2; i++ {
		d := today.AddDate(0, 0, -i).Format(model.DateLayout)
		a.Upsert(model.Day{Date: d, Entries: []model.Entry{{ID: d, Subject: "x"}}})
	}
	if got := a.Streak(); got != 2 {
		t.Errorf("streak = %d, 期望 2", got)
	}
}

// TestNotesFlow 检查随笔的保存、搜索、删除与撤销。
func TestNotesFlow(t *testing.T) {
	a := newTestApp(t)
	today := a.Today.Peek()

	a.OpenNoteEditor(today, "")
	a.SaveNoteEditor()
	if a.NoteEditor.Err.Peek() == "" {
		t.Errorf("空内容应该提示错误")
	}

	a.NoteEditor.Text.Set("今天发生了一件小事")
	a.SaveNoteEditor()
	if len(a.Notes.Peek()) != 1 {
		t.Fatalf("随笔数 = %d", len(a.Notes.Peek()))
	}
	if a.NoteEditor.Open.Peek() {
		t.Errorf("保存后弹窗应该关闭")
	}

	a.NoteQuery.Set("小事")
	if got := len(a.FilteredNotes()); got != 1 {
		t.Errorf("搜索命中 %d 条", got)
	}
	a.NoteQuery.Set("不相干")
	if got := len(a.FilteredNotes()); got != 0 {
		t.Errorf("不该命中，得到 %d 条", got)
	}
	a.NoteQuery.Set("")

	a.DeleteNote(a.Notes.Peek()[0].ID)
	if len(a.Notes.Peek()) != 0 {
		t.Fatalf("删除后还有随笔")
	}
	var undo func()
	for _, toast := range a.TakeToasts() {
		if toast.OnAct != nil {
			undo = toast.OnAct
		}
	}
	if undo == nil {
		t.Fatalf("没有撤销提示")
	}
	undo()
	if len(a.Notes.Peek()) != 1 {
		t.Errorf("撤销后应有 1 条，得到 %d", len(a.Notes.Peek()))
	}
}
