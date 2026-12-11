package journal

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// newTestDatabase 打开一个临时 SQLite 数据库，并在事务里执行随笔的表结构初始化。
//
// 原生模块在当前平台加载失败时跳过测试，让 CI 上的纯 Go 环境也能跑。
func newTestDatabase(t *testing.T) *sqlite.DB {
	t.Helper()

	if err := sqlite.Load(); err != nil {
		t.Skipf("当前平台无法加载 SQLite 原生模块，跳过: %v", err)
	}

	path := filepath.Join(t.TempDir(), "journal-test.db")
	db, err := sqlite.Open(context.Background(), path, sqlite.OpenOptions{})
	if err != nil {
		t.Fatalf("打开临时数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	if err := db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		return Migrator().Migrate(ctx, tx)
	}); err != nil {
		t.Fatalf("初始化随笔表结构失败: %v", err)
	}
	return db
}

// assertEntries 逐条比较两组随笔的字段，CreatedAt 按时刻比较（数据库只存到秒）。
//
// 参数 got 是实际读出的随笔；want 是期望的随笔。
func assertEntries(t *testing.T, got, want []Entry) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("随笔条数 = %d，想要 %d：%+v", len(got), len(want), got)
	}
	for index := range want {
		if got[index].ID != want[index].ID ||
			got[index].Date != want[index].Date ||
			got[index].Content != want[index].Content {
			t.Fatalf("第 %d 条 = %+v，想要 %+v", index, got[index], want[index])
		}
		if !got[index].CreatedAt.Equal(want[index].CreatedAt) {
			t.Fatalf("第 %d 条 CreatedAt = %v，想要 %v", index, got[index].CreatedAt, want[index].CreatedAt)
		}
	}
}

// TestSQLiteRepositoryRoundTrip 覆盖写入后读出的完整往返与默认排序。
func TestSQLiteRepositoryRoundTrip(t *testing.T) {
	repo := NewSQLiteRepository(newTestDatabase(t))
	ctx := context.Background()

	entries, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("读取空库失败: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("空库应读出 0 条，实际 %d 条", len(entries))
	}

	base := time.Date(2026, 12, 11, 9, 30, 0, 0, time.Local)
	saved := []Entry{
		{ID: "older", Date: "2026-12-10", Content: "第一行\n第二行", CreatedAt: base.Add(-24 * time.Hour)},
		{ID: "same-day-early", Date: "2026-12-11", Content: "早上写的", CreatedAt: base.Add(-time.Hour)},
		{ID: "same-day-late", Date: "2026-12-11", Content: "上午写的", CreatedAt: base},
	}
	for _, entry := range saved {
		if err := repo.Save(ctx, entry); err != nil {
			t.Fatalf("保存 %+v 失败: %v", entry, err)
		}
	}

	got, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	// 日期倒序；同一天按写入时刻倒序。
	assertEntries(t, got, []Entry{saved[2], saved[1], saved[0]})
}

// TestSQLiteRepositorySaveUpdates 确认同一 ID 再保存是覆盖而不是新增。
func TestSQLiteRepositorySaveUpdates(t *testing.T) {
	repo := NewSQLiteRepository(newTestDatabase(t))
	ctx := context.Background()

	createdAt := time.Date(2026, 12, 10, 8, 0, 0, 0, time.Local)
	original := Entry{ID: "same-id", Date: "2026-12-10", Content: "原来的内容", CreatedAt: createdAt}
	if err := repo.Save(ctx, original); err != nil {
		t.Fatalf("保存原随笔失败: %v", err)
	}

	updated := Entry{ID: "same-id", Date: "2026-12-11", Content: "改过的内容", CreatedAt: createdAt.Add(time.Hour)}
	if err := repo.Save(ctx, updated); err != nil {
		t.Fatalf("覆盖随笔失败: %v", err)
	}

	got, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	assertEntries(t, got, []Entry{updated})
}

// TestSQLiteRepositoryGeneratesID 确认 ID 为空时由仓库生成，且空正文不写库。
func TestSQLiteRepositoryGeneratesID(t *testing.T) {
	repo := NewSQLiteRepository(newTestDatabase(t))
	ctx := context.Background()

	if err := repo.Save(ctx, Entry{Date: "2026-12-11", Content: "没有 ID 的随笔"}); err != nil {
		t.Fatalf("保存没有 ID 的随笔失败: %v", err)
	}
	got, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("应读出 1 条随笔，实际 %d 条", len(got))
	}
	if got[0].ID == "" {
		t.Fatalf("仓库应生成 ID，实际为空: %+v", got[0])
	}
}

// TestSQLiteRepositoryValidation 覆盖日期与正文的校验，并确认失败时不写库。
func TestSQLiteRepositoryValidation(t *testing.T) {
	repo := NewSQLiteRepository(newTestDatabase(t))
	ctx := context.Background()

	cases := []struct {
		name  string
		entry Entry
	}{
		{name: "日期格式错误", entry: Entry{ID: "bad-format", Date: "2026/12/11", Content: "内容"}},
		{name: "日期不存在", entry: Entry{ID: "bad-day", Date: "2026-02-30", Content: "内容"}},
		{name: "空正文", entry: Entry{ID: "empty", Date: "2026-12-11", Content: ""}},
		{name: "正文只有空白", entry: Entry{ID: "blank", Date: "2026-12-11", Content: "  \n\t "}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := repo.Save(ctx, testCase.entry); err == nil {
				t.Fatalf("Save(%+v) 想要报错，实际成功", testCase.entry)
			}
		})
	}

	got, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("校验失败不应写库，实际读出 %d 条: %+v", len(got), got)
	}
}

// TestSQLiteRepositoryDelete 覆盖删除、删除不存在的 ID 与空 ID。
func TestSQLiteRepositoryDelete(t *testing.T) {
	repo := NewSQLiteRepository(newTestDatabase(t))
	ctx := context.Background()

	base := time.Date(2026, 12, 11, 9, 0, 0, 0, time.Local)
	first := Entry{ID: "first", Date: "2026-12-11", Content: "第一条", CreatedAt: base}
	second := Entry{ID: "second", Date: "2026-12-10", Content: "第二条", CreatedAt: base}
	for _, entry := range []Entry{first, second} {
		if err := repo.Save(ctx, entry); err != nil {
			t.Fatalf("保存 %+v 失败: %v", entry, err)
		}
	}

	if err := repo.Delete(ctx, first.ID); err != nil {
		t.Fatalf("删除随笔失败: %v", err)
	}
	got, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	assertEntries(t, got, []Entry{second})

	if err := repo.Delete(ctx, "missing"); err != nil {
		t.Fatalf("删除不存在的随笔不应报错: %v", err)
	}
	if err := repo.Delete(ctx, ""); err == nil {
		t.Fatal("删除空 ID 的随笔应报错")
	}
}

// TestSQLiteRepositoryReplaceAll 覆盖整体替换、空 ID 生成、校验失败回滚与清空。
func TestSQLiteRepositoryReplaceAll(t *testing.T) {
	repo := NewSQLiteRepository(newTestDatabase(t))
	ctx := context.Background()

	base := time.Date(2026, 12, 11, 9, 0, 0, 0, time.Local)
	initial := Entry{ID: "initial", Date: "2026-12-08", Content: "初始内容", CreatedAt: base}
	if err := repo.Save(ctx, initial); err != nil {
		t.Fatalf("保存初始随笔失败: %v", err)
	}

	replacement := []Entry{
		{ID: "kept", Date: "2026-12-09", Content: "甲", CreatedAt: base},
		{Date: "2026-12-11", Content: "乙", CreatedAt: base.Add(48 * time.Hour)},
	}
	if err := repo.ReplaceAll(ctx, replacement); err != nil {
		t.Fatalf("整体替换失败: %v", err)
	}

	got, err := repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("整体替换后应有 2 条，实际 %d 条: %+v", len(got), got)
	}
	// 日期倒序：12 月 11 日那条（原空 ID）在前，12 月 9 日的 kept 在后。
	if got[0].Date != "2026-12-11" || got[0].Content != "乙" {
		t.Fatalf("整体替换后第一条 = %+v，想要 12 月 11 日的「乙」", got[0])
	}
	if got[0].ID == "" {
		t.Fatalf("整体替换应为空 ID 生成新 ID: %+v", got[0])
	}
	if got[1].ID != "kept" {
		t.Fatalf("整体替换后第二条 ID = %q，想要 %q", got[1].ID, "kept")
	}
	for _, entry := range got {
		if entry.ID == initial.ID {
			t.Fatalf("整体替换后不应保留旧随笔: %+v", entry)
		}
	}

	invalid := []Entry{{ID: "invalid", Date: "非法日期", Content: "内容"}}
	if err := repo.ReplaceAll(ctx, invalid); err == nil {
		t.Fatal("整体替换有非法日期时应报错")
	}
	got, err = repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("整体替换失败不应改动原有数据，实际读出 %d 条: %+v", len(got), got)
	}

	if err := repo.ReplaceAll(ctx, nil); err != nil {
		t.Fatalf("清空随笔失败: %v", err)
	}
	got, err = repo.All(ctx)
	if err != nil {
		t.Fatalf("读取随笔失败: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("清空后应读出 0 条，实际 %d 条", len(got))
	}
}

// TestMigrator 覆盖迁移器的名字与重复执行的幂等性。
func TestMigrator(t *testing.T) {
	db := newTestDatabase(t)
	ctx := context.Background()

	if name := Migrator().Name(); name != "journal" {
		t.Fatalf("Migrator().Name() = %q，想要 %q", name, "journal")
	}
	if err := db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		return Migrator().Migrate(ctx, tx)
	}); err != nil {
		t.Fatalf("重复执行迁移失败: %v", err)
	}

	repo := NewSQLiteRepository(db)
	if err := repo.Save(ctx, Entry{ID: "after-migrate", Date: "2026-12-11", Content: "迁移后可用"}); err != nil {
		t.Fatalf("重复迁移后写入失败: %v", err)
	}
}
