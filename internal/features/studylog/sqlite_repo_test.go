package studylog

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// openTestRepository 在临时目录里打开一个跑过迁移的数据库，返回学记仓库。
//
// SQLite 是 mygo 原生模块，运行环境加载不了它时跳过测试而不是失败，
// 这样没有原生模块的沙箱里其余测试仍然可跑。
func openTestRepository(t *testing.T) *SQLiteRepository {
	t.Helper()
	if err := sqlite.Load(); err != nil {
		t.Skipf("SQLite 原生模块不可用，跳过数据库测试: %v", err)
	}

	databasePath := filepath.Join(t.TempDir(), "flowlog.db")
	db, err := sqlite.Open(context.Background(), databasePath, sqlite.OpenOptions{})
	if err != nil {
		t.Fatalf("打开测试数据库: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("关闭测试数据库: %v", err)
		}
	})

	ctx := context.Background()
	if err := db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		return Migrator().Migrate(ctx, tx)
	}); err != nil {
		t.Fatalf("建学记表: %v", err)
	}
	return NewSQLiteRepository(db)
}

// mustSave 保存一条学记，失败时终止测试。
func mustSave(t *testing.T, repo *SQLiteRepository, entry Entry) {
	t.Helper()
	if err := repo.Save(context.Background(), entry); err != nil {
		t.Fatalf("保存学记 %s: %v", entry.ID, err)
	}
}

// mustAll 读出全部学记，失败时终止测试。
func mustAll(t *testing.T, repo *SQLiteRepository) []Entry {
	t.Helper()
	entries, err := repo.All(context.Background())
	if err != nil {
		t.Fatalf("读取学记: %v", err)
	}
	return entries
}

// pointCountOf 直接数库里某条记录的要点行数，用于确认没有留下孤儿要点。
func pointCountOf(t *testing.T, repo *SQLiteRepository, entryID string) int {
	t.Helper()
	rows, err := repo.db.Query(context.Background(),
		`SELECT COUNT(*) FROM study_points WHERE entry_id = ?`, entryID)
	if err != nil {
		t.Fatalf("统计要点: %v", err)
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return 0
	}
	return int(columnInt(rows.Values[0][0]))
}

// assertSameEntry 逐字段比较两条学记，时间用 Equal 比较以忽略时区表示差异。
func assertSameEntry(t *testing.T, label string, got, want Entry) {
	t.Helper()
	if got.ID != want.ID || got.Date != want.Date || got.Subject != want.Subject ||
		got.Chapter != want.Chapter || got.Section != want.Section ||
		got.Note != want.Note || got.Minutes != want.Minutes {
		t.Errorf("%s 记录字段不一致:\n got = %+v\nwant = %+v", label, got, want)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("%s CreatedAt = %v，期望 %v", label, got.CreatedAt, want.CreatedAt)
	}
	if len(got.Points) != len(want.Points) {
		t.Fatalf("%s 要点数 = %d，期望 %d", label, len(got.Points), len(want.Points))
	}
	for index := range want.Points {
		if got.Points[index] != want.Points[index] {
			t.Errorf("%s 第 %d 条要点 = %+v，期望 %+v", label, index+1, got.Points[index], want.Points[index])
		}
	}
}

// TestMigratorNameAndIdempotent 覆盖迁移器的名字与重复执行。
func TestMigratorNameAndIdempotent(t *testing.T) {
	if got, want := Migrator().Name(), "studylog"; got != want {
		t.Errorf("Migrator().Name() = %q，期望 %q", got, want)
	}

	repo := openTestRepository(t)
	ctx := context.Background()
	// openTestRepository 已经迁移过一次；再执行一次不应报错。
	if err := repo.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		return Migrator().Migrate(ctx, tx)
	}); err != nil {
		t.Fatalf("重复执行迁移: %v", err)
	}
}

// TestSQLiteRepositoryAllEmpty 覆盖空库读取。
func TestSQLiteRepositoryAllEmpty(t *testing.T) {
	repo := openTestRepository(t)
	entries := mustAll(t, repo)
	if entries == nil {
		t.Error("空库 All() 返回 nil，期望空切片")
	}
	if len(entries) != 0 {
		t.Errorf("空库 All() 返回 %d 条，期望 0 条", len(entries))
	}
}

// TestSQLiteRepositoryRoundTrip 覆盖保存、读取、更新、删除与按天删除的完整来回。
func TestSQLiteRepositoryRoundTrip(t *testing.T) {
	repo := openTestRepository(t)
	ctx := context.Background()
	at := func(second int64) time.Time { return time.Unix(second, 0) }

	first := Entry{
		ID:        "entry-first",
		Date:      "2026-11-13",
		Subject:   "计算机组成原理",
		Chapter:   "第 4 章 存储系统",
		Section:   "第 8 节 虚拟存储器",
		Note:      "页表与 TLB",
		Minutes:   45,
		CreatedAt: at(1_700_000_000),
		Points: []Point{
			{ID: "point-first-1", Text: "页式虚拟存储器的地址映射", Done: true},
			{ID: "point-first-2", Text: "页表的结构与访问流程"},
		},
	}
	second := Entry{
		ID:        "entry-second",
		Date:      "2026-11-13",
		Subject:   "英语",
		CreatedAt: at(1_700_000_060),
		Points:    []Point{{ID: "point-second-1", Text: "Vocabulary"}},
	}
	third := Entry{
		ID:        "entry-third",
		Date:      "2026-11-14",
		Subject:   "数学",
		CreatedAt: at(1_700_086_400),
		Points:    []Point{},
	}
	// 故意乱序保存，确认读取顺序只由日期与写入时刻决定。
	mustSave(t, repo, second)
	mustSave(t, repo, third)
	mustSave(t, repo, first)

	// 读取：日期倒序；同一天按写入时刻正序。
	entries := mustAll(t, repo)
	if len(entries) != 3 {
		t.Fatalf("All() 返回 %d 条，期望 3 条", len(entries))
	}
	wantIDs := []string{"entry-third", "entry-first", "entry-second"}
	for index, want := range wantIDs {
		if entries[index].ID != want {
			t.Fatalf("All()[%d].ID = %q，期望 %q", index, entries[index].ID, want)
		}
	}
	assertSameEntry(t, "first 记录", entries[1], first)
	assertSameEntry(t, "second 记录", entries[2], second)
	if entries[2].Points[0].Done {
		t.Error("second 记录的要点不应是已复习状态")
	}

	// 更新：覆盖同一条记录，要点整体替换，旧要点不留孤儿。
	updatedFirst := first
	updatedFirst.Subject = "计算机体系结构"
	updatedFirst.Points = []Point{
		{ID: "point-first-2", Text: "页表的结构与访问流程", Done: true},
		{ID: "point-first-3", Text: "缺页中断的处理流程"},
	}
	mustSave(t, repo, updatedFirst)
	entries = mustAll(t, repo)
	if len(entries) != 3 {
		t.Fatalf("更新后 All() 返回 %d 条，期望 3 条", len(entries))
	}
	assertSameEntry(t, "更新后的 first 记录", entries[1], updatedFirst)
	if got, want := pointCountOf(t, repo, first.ID), 2; got != want {
		t.Errorf("更新后 first 记录的要点行数 = %d，期望 %d", got, want)
	}

	// 删除一条：记录与要点一起消失，其余不受影响。
	if err := repo.Delete(ctx, second.ID); err != nil {
		t.Fatalf("删除 second 记录: %v", err)
	}
	entries = mustAll(t, repo)
	if len(entries) != 2 {
		t.Fatalf("删除后 All() 返回 %d 条，期望 2 条", len(entries))
	}
	if got := pointCountOf(t, repo, second.ID); got != 0 {
		t.Errorf("删除后 second 记录仍有 %d 条要点，期望 0 条", got)
	}

	// 按天删除：11-13 的两条都消失，只剩 11-14 的数学记录。
	if err := repo.DeleteDate(ctx, "2026-11-13"); err != nil {
		t.Fatalf("删除 2026-11-13 学记: %v", err)
	}
	entries = mustAll(t, repo)
	if len(entries) != 1 || entries[0].ID != third.ID {
		t.Fatalf("按天删除后 All() = %+v，期望只剩 third 记录", entries)
	}
	if got := pointCountOf(t, repo, first.ID); got != 0 {
		t.Errorf("按天删除后 first 记录仍有 %d 条要点，期望 0 条", got)
	}

	// 删除不存在的记录与日期不报错。
	if err := repo.Delete(ctx, "entry-missing"); err != nil {
		t.Errorf("删除不存在的记录返回错误: %v", err)
	}
	if err := repo.DeleteDate(ctx, "2000-01-01"); err != nil {
		t.Errorf("删除不存在的日期返回错误: %v", err)
	}
}

// TestSQLiteRepositoryReplaceAll 覆盖用备份整体替换全部学记。
func TestSQLiteRepositoryReplaceAll(t *testing.T) {
	repo := openTestRepository(t)
	ctx := context.Background()

	old := Entry{
		ID: "entry-old", Date: "2026-11-13", Subject: "数学",
		CreatedAt: time.Unix(1_700_000_000, 0),
		Points:    []Point{{ID: "point-old", Text: "旧要点"}},
	}
	mustSave(t, repo, old)

	restored := []Entry{
		{
			ID: "entry-restored", Date: "2026-11-15", Subject: "物理", Note: "备份恢复",
			CreatedAt: time.Unix(1_700_100_000, 0),
			Points: []Point{
				{ID: "point-restored-1", Text: "牛顿第二定律", Done: true},
				{ID: "point-restored-2", Text: "动量守恒"},
			},
		},
	}
	if err := repo.ReplaceAll(ctx, restored); err != nil {
		t.Fatalf("整体替换学记: %v", err)
	}

	entries := mustAll(t, repo)
	if len(entries) != 1 {
		t.Fatalf("替换后 All() 返回 %d 条，期望 1 条", len(entries))
	}
	assertSameEntry(t, "恢复的记录", entries[0], restored[0])
	if got := pointCountOf(t, repo, old.ID); got != 0 {
		t.Errorf("替换后旧记录仍有 %d 条要点，期望 0 条", got)
	}

	// 空列表也是合法的替换：清空全部学记。
	if err := repo.ReplaceAll(ctx, nil); err != nil {
		t.Fatalf("用空列表替换学记: %v", err)
	}
	if entries := mustAll(t, repo); len(entries) != 0 {
		t.Errorf("清空后 All() 返回 %d 条，期望 0 条", len(entries))
	}
}

// TestSQLiteRepositoryValidation 覆盖日期、科目与 ID 校验，以及校验失败不落库。
func TestSQLiteRepositoryValidation(t *testing.T) {
	repo := openTestRepository(t)
	ctx := context.Background()

	tests := []struct {
		name      string
		entry     Entry
		wantInErr string
	}{
		{name: "日期格式不对", entry: Entry{Date: "2026/11/13", Subject: "数学"}, wantInErr: "日期"},
		{name: "日期为空", entry: Entry{Date: "", Subject: "数学"}, wantInErr: "日期"},
		{name: "科目为空", entry: Entry{Date: "2026-11-13", Subject: "   "}, wantInErr: "科目"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := repo.Save(ctx, test.entry)
			if err == nil {
				t.Fatal("Save() 返回 nil，期望校验错误")
			}
			if !strings.Contains(err.Error(), test.wantInErr) {
				t.Errorf("Save() 错误 = %q，期望包含 %q", err, test.wantInErr)
			}
		})
	}

	if err := repo.Delete(ctx, "  "); err == nil || !strings.Contains(err.Error(), "ID") {
		t.Errorf("Delete() 空 ID 的错误 = %v，期望包含 ID", err)
	}
	if err := repo.DeleteDate(ctx, "不是日期"); err == nil || !strings.Contains(err.Error(), "日期") {
		t.Errorf("DeleteDate() 非法日期的错误 = %v，期望包含日期", err)
	}

	// ReplaceAll 先整体校验：有一条非法就整体失败，库里保持原样。
	valid := Entry{ID: "entry-valid", Date: "2026-11-13", Subject: "数学"}
	mustSave(t, repo, valid)
	invalid := Entry{ID: "entry-invalid", Date: "2026-11-13", Subject: ""}
	if err := repo.ReplaceAll(ctx, []Entry{valid, invalid}); err == nil {
		t.Fatal("ReplaceAll() 返回 nil，期望校验错误")
	}
	entries := mustAll(t, repo)
	if len(entries) != 1 || entries[0].ID != valid.ID {
		t.Fatalf("校验失败的 ReplaceAll 改动了数据: %+v", entries)
	}
}

// TestSQLiteRepositoryGeneratesIDs 覆盖空 ID、空 CreatedAt 与要点顺序的补齐。
func TestSQLiteRepositoryGeneratesIDs(t *testing.T) {
	repo := openTestRepository(t)

	generated := Entry{
		Date:    "2026-11-13",
		Subject: "数学",
		Points:  []Point{{Text: "第一条"}, {Text: "第二条"}},
	}
	mustSave(t, repo, generated)

	entries := mustAll(t, repo)
	if len(entries) != 1 {
		t.Fatalf("All() 返回 %d 条，期望 1 条", len(entries))
	}
	entry := entries[0]
	if entry.ID == "" {
		t.Error("保存后记录 ID 仍为空")
	}
	if entry.CreatedAt.IsZero() {
		t.Error("保存后 CreatedAt 仍为零值")
	}
	if len(entry.Points) != 2 {
		t.Fatalf("要点数 = %d，期望 2", len(entry.Points))
	}
	for index, want := range []string{"第一条", "第二条"} {
		if entry.Points[index].Text != want {
			t.Errorf("第 %d 条要点 = %q，期望 %q", index+1, entry.Points[index].Text, want)
		}
		if entry.Points[index].ID == "" {
			t.Errorf("第 %d 条要点保存后 ID 仍为空", index+1)
		}
	}
}

// TestSQLiteRepositoryContextCancelled 覆盖取消的上下文不会写出数据。
func TestSQLiteRepositoryContextCancelled(t *testing.T) {
	repo := openTestRepository(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := repo.Save(ctx, Entry{ID: "entry-cancelled", Date: "2026-11-13", Subject: "数学"})
	if err == nil {
		t.Fatal("Save() 使用已取消的上下文返回 nil，期望错误")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Save() 错误 = %v，期望包含 context.Canceled", err)
	}
	if entries := mustAll(t, repo); len(entries) != 0 {
		t.Errorf("取消保存后库里有 %d 条记录，期望 0 条", len(entries))
	}
}
