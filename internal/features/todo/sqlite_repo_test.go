package todo

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// openTestDatabase 打开一个临时数据库，连续执行两次迁移（验证 DDL 幂等）。
//
// 参数 t 是当前测试；数据库在测试结束时关闭。SQLite 原生模块不可用时跳过
// 测试，因为仓库测试必须真正跑 SQL。
func openTestDatabase(t *testing.T) *sqlite.DB {
	t.Helper()
	if err := sqlite.Load(); err != nil {
		t.Skipf("SQLite 原生模块不可用，跳过仓库测试: %v", err)
	}
	path := filepath.Join(t.TempDir(), "flowlog.db")
	database, err := sqlite.Open(context.Background(), path, sqlite.OpenOptions{})
	if err != nil {
		t.Fatalf("打开临时数据库: %v", err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("关闭临时数据库: %v", err)
		}
	})
	ctx := context.Background()
	for round := 1; round <= 2; round++ {
		err := database.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
			return Migrator().Migrate(ctx, tx)
		})
		if err != nil {
			t.Fatalf("第 %d 次执行迁移: %v", round, err)
		}
	}
	return database
}

// openTestRepository 基于临时数据库创建待办仓库。
//
// 参数 t 是当前测试。
func openTestRepository(t *testing.T) *SQLiteRepository {
	t.Helper()
	return NewSQLiteRepository(openTestDatabase(t))
}

// TestMigratorName 只检查迁移器的名字，不需要原生模块。
func TestMigratorName(t *testing.T) {
	if got := Migrator().Name(); got != "todo" {
		t.Errorf("Migrator().Name() = %q，想要 %q", got, "todo")
	}
}

// TestMigratorCreatesSchema 校验表结构与设计稿 §4 完全一致。
func TestMigratorCreatesSchema(t *testing.T) {
	database := openTestDatabase(t)
	ctx := context.Background()

	table, err := database.Query(ctx, `PRAGMA table_info(todos)`)
	if err != nil {
		t.Fatalf("读取 todos 表结构: %v", err)
	}
	columns := make([]string, 0, len(table.Values))
	for _, row := range table.Values {
		columns = append(columns, columnText(row[1]))
	}
	wantColumns := []string{"id", "title", "done", "priority", "due_on", "created_at", "done_at"}
	if !slices.Equal(columns, wantColumns) {
		t.Errorf("todos 列 = %v，想要 %v", columns, wantColumns)
	}

	indexes, err := database.Query(ctx, `PRAGMA index_list(todos)`)
	if err != nil {
		t.Fatalf("读取 todos 索引: %v", err)
	}
	indexNames := make([]string, 0, len(indexes.Values))
	for _, row := range indexes.Values {
		indexNames = append(indexNames, columnText(row[1]))
	}
	if !slices.Contains(indexNames, "todos_by_state") {
		t.Errorf("todos 索引 = %v，缺少 todos_by_state", indexNames)
	}
}

// TestSQLiteRepositoryRoundTrip 覆盖保存与读取的完整往返。
func TestSQLiteRepositoryRoundTrip(t *testing.T) {
	repository := openTestRepository(t)
	ctx := context.Background()
	created := time.Date(2026, 12, 11, 9, 30, 0, 0, time.Local)
	completedAt := time.Date(2026, 12, 11, 18, 5, 0, 0, time.Local)

	items := []Todo{
		{ID: "b-todo", Title: "  写周报  ", Priority: PriorityHigh, DueOn: "2026-12-12", CreatedAt: created},
		{ID: "a-todo", Title: "读文档", Done: true, Priority: PriorityMedium, CreatedAt: created.Add(-time.Hour), DoneAt: completedAt},
		{ID: "c-todo", Title: "没有截止日期", Priority: Priority(9), CreatedAt: created.Add(-2 * time.Hour)},
	}
	for _, item := range items {
		if err := repository.Save(ctx, item); err != nil {
			t.Fatalf("保存 %q: %v", item.ID, err)
		}
	}

	all, err := repository.All(ctx)
	if err != nil {
		t.Fatalf("读取全部待办: %v", err)
	}
	if all == nil {
		t.Fatal("All 应返回非 nil 空切片")
	}
	// 顺序按 done ASC、priority DESC、created_at DESC：未完成的高重要级在前，
	// 未完成且重要级归一为 none 的其次，最后是已完成的。
	wantOrder := []string{"b-todo", "c-todo", "a-todo"}
	if got := idsOf(all); !slices.Equal(got, wantOrder) {
		t.Errorf("All 顺序 = %v，想要 %v", got, wantOrder)
	}

	byID := make(map[string]Todo, len(all))
	for _, item := range all {
		byID[item.ID] = item
	}

	saved := byID["b-todo"]
	if saved.Title != "写周报" {
		t.Errorf("标题应去掉首尾空白，得到 %q", saved.Title)
	}
	if saved.Priority != PriorityHigh {
		t.Errorf("b-todo 重要级 = %v，想要 %v", saved.Priority, PriorityHigh)
	}
	if saved.DueOn != "2026-12-12" {
		t.Errorf("b-todo 截止日期 = %q，想要 %q", saved.DueOn, "2026-12-12")
	}
	if !saved.CreatedAt.Equal(created) {
		t.Errorf("b-todo 创建时间 = %v，想要 %v", saved.CreatedAt, created)
	}
	if !saved.DoneAt.IsZero() {
		t.Errorf("未完成待办的完成时间应为零值，得到 %v", saved.DoneAt)
	}

	completed := byID["a-todo"]
	if !completed.Done {
		t.Error("a-todo 应为已完成")
	}
	if !completed.DoneAt.Equal(completedAt) {
		t.Errorf("a-todo 完成时间 = %v，想要 %v", completed.DoneAt, completedAt)
	}

	unknownPriority := byID["c-todo"]
	if unknownPriority.Priority != PriorityNone {
		t.Errorf("未知重要级应收敛为 PriorityNone，得到 %v", unknownPriority.Priority)
	}
}

// TestSQLiteRepositoryZeroTimes 覆盖零值时间：库里存 0，读出来仍是零值。
func TestSQLiteRepositoryZeroTimes(t *testing.T) {
	repository := openTestRepository(t)
	ctx := context.Background()
	if err := repository.Save(ctx, Todo{ID: "zero", Title: "没有时间"}); err != nil {
		t.Fatalf("保存: %v", err)
	}
	all, err := repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("应有 1 条待办，得到 %d", len(all))
	}
	if !all[0].CreatedAt.IsZero() {
		t.Errorf("创建时间应为零值，得到 %v", all[0].CreatedAt)
	}
	if !all[0].DoneAt.IsZero() {
		t.Errorf("完成时间应为零值，得到 %v", all[0].DoneAt)
	}
}

// TestSQLiteRepositoryValidation 覆盖保存前的校验与规范化。
func TestSQLiteRepositoryValidation(t *testing.T) {
	repository := openTestRepository(t)
	ctx := context.Background()

	invalid := []struct {
		name string
		todo Todo
	}{
		{"标题为空", Todo{ID: "empty-title", Title: ""}},
		{"标题只有空白", Todo{ID: "blank-title", Title: "   "}},
		{"截止日期越界", Todo{ID: "bad-due", Title: "标题", DueOn: "2026-13-01"}},
		{"截止日期格式错误", Todo{ID: "bad-format", Title: "标题", DueOn: "12/12/2026"}},
	}
	for _, testCase := range invalid {
		if err := repository.Save(ctx, testCase.todo); err == nil {
			t.Errorf("%s：Save 应返回错误", testCase.name)
		}
	}
	all, err := repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("校验失败的条目不应写入，得到 %d 条", len(all))
	}

	if err := repository.Save(ctx, Todo{ID: "good", Title: "  有效标题 ", DueOn: " 2026-12-12 "}); err != nil {
		t.Fatalf("保存合法待办: %v", err)
	}
	all, err = repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if len(all) != 1 || all[0].Title != "有效标题" || all[0].DueOn != "2026-12-12" {
		t.Errorf("合法待办保存后 = %#v，想要标题去空白、截止日期规范化", all)
	}

	// ID 为空时仓库负责生成，方便从备份恢复没有主键的数据。
	if err := repository.Save(ctx, Todo{Title: "自动生成 ID"}); err != nil {
		t.Fatalf("保存不带 ID 的待办: %v", err)
	}
	all, err = repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	generated := ""
	for _, item := range all {
		if item.Title == "自动生成 ID" {
			generated = item.ID
		}
	}
	if generated == "" {
		t.Error("仓库应为没有 ID 的待办生成 ID")
	}
}

// TestSQLiteRepositoryDelete 覆盖单条删除与并发安全的批量删除。
func TestSQLiteRepositoryDelete(t *testing.T) {
	repository := openTestRepository(t)
	ctx := context.Background()
	for _, id := range []string{"a", "b", "c"} {
		if err := repository.Save(ctx, Todo{ID: id, Title: id}); err != nil {
			t.Fatalf("保存 %q: %v", id, err)
		}
	}

	if err := repository.Delete(ctx, "b"); err != nil {
		t.Fatalf("删除 b: %v", err)
	}
	all, err := repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if got := idsOf(all); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("删除后 = %v，想要 [a c]", got)
	}

	// 删除不存在的 ID 不算错误；空 ID 是调用错误。
	if err := repository.Delete(ctx, "missing"); err != nil {
		t.Errorf("删除不存在的待办不应报错: %v", err)
	}
	if err := repository.Delete(ctx, "  "); err == nil {
		t.Error("删除空 ID 应返回错误")
	}

	if err := repository.DeleteMany(ctx, []string{"a", "c", "missing", " "}); err != nil {
		t.Fatalf("批量删除: %v", err)
	}
	all, err = repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("批量删除后应清空，得到 %d 条", len(all))
	}
	if err := repository.DeleteMany(ctx, nil); err != nil {
		t.Errorf("批量删除空列表不应报错: %v", err)
	}
}

// TestSQLiteRepositoryReplaceAll 覆盖整体替换，包括非法条目时整体回滚。
func TestSQLiteRepositoryReplaceAll(t *testing.T) {
	repository := openTestRepository(t)
	ctx := context.Background()
	if err := repository.Save(ctx, Todo{ID: "old", Title: "旧数据"}); err != nil {
		t.Fatalf("保存旧数据: %v", err)
	}

	replacement := []Todo{
		{ID: "new-a", Title: "新数据 A", Priority: PriorityHigh},
		{ID: "new-b", Title: "新数据 B", DueOn: "2026-12-20"},
	}
	if err := repository.ReplaceAll(ctx, replacement); err != nil {
		t.Fatalf("整体替换: %v", err)
	}
	all, err := repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("整体替换后应有 2 条，得到 %d", len(all))
	}
	if !slices.Contains(idsOf(all), "new-a") || slices.Contains(idsOf(all), "old") {
		t.Errorf("整体替换结果 = %v", idsOf(all))
	}

	// 非法条目必须让整个替换回滚，旧数据保持不变。
	badReplacement := []Todo{
		{ID: "keep", Title: "合法"},
		{ID: "bad", Title: "  "},
	}
	if err := repository.ReplaceAll(ctx, badReplacement); err == nil {
		t.Fatal("含非法条目的替换应返回错误")
	}
	all, err = repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if got := idsOf(all); !slices.Equal(got, []string{"new-a", "new-b"}) {
		t.Errorf("失败的替换应回滚，得到 %v", got)
	}

	// 空列表清空全部。
	if err := repository.ReplaceAll(ctx, []Todo{}); err != nil {
		t.Fatalf("用空列表替换: %v", err)
	}
	all, err = repository.All(ctx)
	if err != nil {
		t.Fatalf("读取: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("空列表替换后应清空，得到 %d 条", len(all))
	}
}
