package documents

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// testTimeBase 是测试里用的固定时间，避免依赖当前时钟。
var testTimeBase = time.Unix(1_700_000_000, 0)

// newTestRepository 打开临时数据库、执行 documents 建表，返回数据仓库与连接。
//
// 原生 SQLite 模块在这台机器上不可用时直接跳过测试（与 app 的测试策略一致）。
func newTestRepository(t *testing.T) (*SQLiteRepository, *sqlite.DB) {
	t.Helper()
	if err := sqlite.Load(); err != nil {
		t.Skipf("原生 SQLite 模块不可用，跳过: %v", err)
	}
	dbPath := filepath.Join(t.TempDir(), "flowlog-doc-test.db")
	db, err := sqlite.Open(context.Background(), dbPath, sqlite.OpenOptions{})
	if err != nil {
		t.Fatalf("打开测试数据库: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("关闭测试数据库: %v", err)
		}
	})
	migrateTestSchema(t, db)
	return NewSQLiteRepository(db), db
}

// migrateTestSchema 在事务里执行 documents 的表结构初始化。
func migrateTestSchema(t *testing.T, db *sqlite.DB) {
	t.Helper()
	ctx := context.Background()
	err := db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		return Migrator().Migrate(ctx, tx)
	})
	if err != nil {
		t.Fatalf("创建文稿表结构: %v", err)
	}
}

// TestMigratorName 验证迁移器的 feature 名。
func TestMigratorName(t *testing.T) {
	if got := Migrator().Name(); got != "documents" {
		t.Errorf("Migrator().Name() = %q，期望 %q", got, "documents")
	}
}

// TestMigratorIdempotent 验证表结构初始化可以重复执行。
func TestMigratorIdempotent(t *testing.T) {
	repository, db := newTestRepository(t)
	migrateTestSchema(t, db)

	vault := Vault{
		ID:      "vault-idempotent",
		Path:    filepath.Join(t.TempDir(), "vault"),
		Name:    "vault",
		AddedAt: testTimeBase,
	}
	if err := repository.AddVault(context.Background(), vault); err != nil {
		t.Fatalf("重复执行迁移后写入仓库失败: %v", err)
	}
}

// TestSQLiteRepositoryVaults 覆盖仓库的增删查、排序与重复路径错误。
func TestSQLiteRepositoryVaults(t *testing.T) {
	repository, _ := newTestRepository(t)
	ctx := context.Background()
	tempDir := t.TempDir()

	early := Vault{
		ID:      "vault-early",
		Path:    filepath.Join(tempDir, "early"),
		Name:    "early",
		AddedAt: testTimeBase.Add(1 * time.Second),
	}
	late := Vault{
		ID:      "vault-late",
		Path:    filepath.Join(tempDir, "late"),
		Name:    "late",
		AddedAt: testTimeBase.Add(3 * time.Second),
	}
	// 故意先加晚的、再加早的，验证查询按 added_at 排序而不是插入顺序。
	if err := repository.AddVault(ctx, late); err != nil {
		t.Fatalf("添加仓库 late: %v", err)
	}
	if err := repository.AddVault(ctx, early); err != nil {
		t.Fatalf("添加仓库 early: %v", err)
	}

	vaults, err := repository.Vaults(ctx)
	if err != nil {
		t.Fatalf("读取仓库: %v", err)
	}
	if len(vaults) != 2 {
		t.Fatalf("仓库数量 = %d，期望 2", len(vaults))
	}
	if vaults[0].ID != early.ID || vaults[1].ID != late.ID {
		t.Fatalf("仓库顺序 = [%s %s]，期望 [%s %s]",
			vaults[0].ID, vaults[1].ID, early.ID, late.ID)
	}
	if vaults[0].Path != early.Path || vaults[0].Name != early.Name {
		t.Errorf("仓库字段 = %+v，期望 %+v", vaults[0], early)
	}
	if !vaults[0].AddedAt.Equal(early.AddedAt) {
		t.Errorf("仓库 AddedAt = %v，期望 %v", vaults[0].AddedAt, early.AddedAt)
	}

	// 同一路径重复添加要给出明确的中文错误。
	duplicate := Vault{
		ID:      "vault-duplicate",
		Path:    early.Path,
		Name:    "duplicate",
		AddedAt: testTimeBase,
	}
	err = repository.AddVault(ctx, duplicate)
	if !errors.Is(err, errVaultExists) {
		t.Fatalf("重复路径错误 = %v，期望 errVaultExists", err)
	}
	if !strings.Contains(err.Error(), "已经添加过") {
		t.Errorf("重复路径错误文案不合适: %v", err)
	}

	if err := repository.RemoveVault(ctx, early.ID); err != nil {
		t.Fatalf("移除仓库: %v", err)
	}
	if err := repository.RemoveVault(ctx, "not-exist"); err != nil {
		t.Fatalf("移除不存在的仓库不应该报错: %v", err)
	}
	vaults, err = repository.Vaults(ctx)
	if err != nil {
		t.Fatalf("再次读取仓库: %v", err)
	}
	if len(vaults) != 1 || vaults[0].ID != late.ID {
		t.Fatalf("移除后仓库 = %+v，期望只剩 late", vaults)
	}
}

// TestSQLiteRepositoryLinks 覆盖链接的增删查、排序、重复与最近打开时间。
func TestSQLiteRepositoryLinks(t *testing.T) {
	repository, _ := newTestRepository(t)
	ctx := context.Background()
	tempDir := t.TempDir()

	first := LinkedFile{
		ID:           "link-first",
		Path:         filepath.Join(tempDir, "first.md"),
		AddedAt:      testTimeBase,
		LastOpenedAt: time.Time{},
	}
	second := LinkedFile{
		ID:           "link-second",
		Path:         filepath.Join(tempDir, "second.md"),
		AddedAt:      testTimeBase.Add(2 * time.Second),
		LastOpenedAt: testTimeBase.Add(5 * time.Second),
	}
	if err := repository.AddLink(ctx, second); err != nil {
		t.Fatalf("添加链接 second: %v", err)
	}
	if err := repository.AddLink(ctx, first); err != nil {
		t.Fatalf("添加链接 first: %v", err)
	}

	links, err := repository.Links(ctx)
	if err != nil {
		t.Fatalf("读取链接: %v", err)
	}
	if len(links) != 2 {
		t.Fatalf("链接数量 = %d，期望 2", len(links))
	}
	if links[0].ID != first.ID || links[1].ID != second.ID {
		t.Fatalf("链接顺序 = [%s %s]，期望 [%s %s]",
			links[0].ID, links[1].ID, first.ID, second.ID)
	}
	if !links[0].LastOpenedAt.IsZero() {
		t.Errorf("没打开过的链接 LastOpenedAt = %v，期望零值", links[0].LastOpenedAt)
	}
	if !links[1].LastOpenedAt.Equal(second.LastOpenedAt) {
		t.Errorf("链接 LastOpenedAt = %v，期望 %v", links[1].LastOpenedAt, second.LastOpenedAt)
	}

	touchedAt := testTimeBase.Add(10 * time.Second)
	if err := repository.TouchLink(ctx, first.ID, touchedAt); err != nil {
		t.Fatalf("更新最近打开时间: %v", err)
	}
	links, err = repository.Links(ctx)
	if err != nil {
		t.Fatalf("更新后读取链接: %v", err)
	}
	if !links[0].LastOpenedAt.Equal(touchedAt) {
		t.Errorf("更新后 LastOpenedAt = %v，期望 %v", links[0].LastOpenedAt, touchedAt)
	}

	duplicate := LinkedFile{
		ID:      "link-duplicate",
		Path:    first.Path,
		AddedAt: testTimeBase,
	}
	err = repository.AddLink(ctx, duplicate)
	if !errors.Is(err, errLinkExists) {
		t.Fatalf("重复链接错误 = %v，期望 errLinkExists", err)
	}
	if !strings.Contains(err.Error(), "已经添加过") {
		t.Errorf("重复链接错误文案不合适: %v", err)
	}

	if err := repository.RemoveLink(ctx, first.ID); err != nil {
		t.Fatalf("取消链接: %v", err)
	}
	if err := repository.RemoveLink(ctx, "not-exist"); err != nil {
		t.Fatalf("移除不存在的链接不应该报错: %v", err)
	}
	links, err = repository.Links(ctx)
	if err != nil {
		t.Fatalf("再次读取链接: %v", err)
	}
	if len(links) != 1 || links[0].ID != second.ID {
		t.Fatalf("移除后链接 = %+v，期望只剩 second", links)
	}
}

// TestSQLiteRepositoryReplaceAll 覆盖整体替换（备份恢复）与失败回滚。
func TestSQLiteRepositoryReplaceAll(t *testing.T) {
	repository, _ := newTestRepository(t)
	ctx := context.Background()
	tempDir := t.TempDir()

	initialVault := Vault{
		ID:      "vault-initial",
		Path:    filepath.Join(tempDir, "initial"),
		Name:    "initial",
		AddedAt: testTimeBase,
	}
	initialLink := LinkedFile{
		ID:           "link-initial",
		Path:         filepath.Join(tempDir, "initial.md"),
		AddedAt:      testTimeBase,
		LastOpenedAt: testTimeBase,
	}
	if err := repository.AddVault(ctx, initialVault); err != nil {
		t.Fatalf("添加初始仓库: %v", err)
	}
	if err := repository.AddLink(ctx, initialLink); err != nil {
		t.Fatalf("添加初始链接: %v", err)
	}

	restoredVault := Vault{
		ID:      "vault-restored",
		Path:    filepath.Join(tempDir, "restored"),
		Name:    "restored",
		AddedAt: testTimeBase.Add(7 * time.Second),
	}
	restoredLink := LinkedFile{
		ID:           "link-restored",
		Path:         filepath.Join(tempDir, "restored.md"),
		AddedAt:      testTimeBase.Add(7 * time.Second),
		LastOpenedAt: testTimeBase.Add(8 * time.Second),
	}
	if err := repository.ReplaceAll(ctx, []Vault{restoredVault}, []LinkedFile{restoredLink}); err != nil {
		t.Fatalf("整体替换: %v", err)
	}
	vaults, err := repository.Vaults(ctx)
	if err != nil {
		t.Fatalf("替换后读取仓库: %v", err)
	}
	if len(vaults) != 1 || vaults[0].ID != restoredVault.ID {
		t.Fatalf("替换后仓库 = %+v，期望只有 restored", vaults)
	}
	links, err := repository.Links(ctx)
	if err != nil {
		t.Fatalf("替换后读取链接: %v", err)
	}
	if len(links) != 1 || links[0].ID != restoredLink.ID {
		t.Fatalf("替换后链接 = %+v，期望只有 restored", links)
	}

	// 替换数据里有重复路径时整个事务回滚，原来的数据保持不变。
	rollbackVault := Vault{
		ID:   "vault-rollback",
		Path: restoredVault.Path,
		Name: "rollback",
	}
	rollbackVaultAgain := Vault{
		ID:   "vault-rollback-again",
		Path: restoredVault.Path,
		Name: "rollback again",
	}
	rollbackLink := LinkedFile{
		ID:   "link-rollback",
		Path: filepath.Join(tempDir, "rollback.md"),
	}
	err = repository.ReplaceAll(ctx, []Vault{rollbackVault, rollbackVaultAgain}, []LinkedFile{rollbackLink})
	if err == nil {
		t.Fatal("替换成重复路径应该返回错误")
	}
	vaults, err = repository.Vaults(ctx)
	if err != nil {
		t.Fatalf("回滚后读取仓库: %v", err)
	}
	if len(vaults) != 1 || vaults[0].ID != restoredVault.ID {
		t.Fatalf("回滚后仓库 = %+v，期望仍是 restored", vaults)
	}
	links, err = repository.Links(ctx)
	if err != nil {
		t.Fatalf("回滚后读取链接: %v", err)
	}
	if len(links) != 1 || links[0].ID != restoredLink.ID {
		t.Fatalf("回滚后链接 = %+v，期望仍是 restored", links)
	}

	// 传空切片表示清空。
	if err := repository.ReplaceAll(ctx, nil, nil); err != nil {
		t.Fatalf("清空文稿数据: %v", err)
	}
	vaults, err = repository.Vaults(ctx)
	if err != nil {
		t.Fatalf("清空后读取仓库: %v", err)
	}
	if len(vaults) != 0 {
		t.Fatalf("清空后仓库 = %+v，期望为空", vaults)
	}
	links, err = repository.Links(ctx)
	if err != nil {
		t.Fatalf("清空后读取链接: %v", err)
	}
	if len(links) != 0 {
		t.Fatalf("清空后链接 = %+v，期望为空", links)
	}
}
