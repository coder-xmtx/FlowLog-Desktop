package journal

import (
	"context"
	"fmt"

	"flowlog-desktop/internal/shared/database"

	"github.com/egoist/mygo/plugins/sqlite"
)

// schemaStatements 是随笔的表与索引，全部使用 IF NOT EXISTS，可以按顺序重复执行。
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS journal_entries (
		id         TEXT PRIMARY KEY,
		entry_date TEXT NOT NULL,
		content    TEXT NOT NULL,
		created_at INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS journal_entries_by_date
		ON journal_entries(entry_date DESC, created_at DESC)`,
}

// migrator 是 journal 的表结构初始化器。
type migrator struct{}

// 编译期确认 migrator 实现了 database.Migrator。
var _ database.Migrator = migrator{}

// Migrator 返回随笔的表结构初始化器，由 shared/database 在启动时统一执行。
func Migrator() database.Migrator {
	return migrator{}
}

// Name 返回 feature 名，用于迁移错误信息与日志。
func (migrator) Name() string {
	return "journal"
}

// Migrate 在事务里创建 journal_entries 表与按日期查询的索引；可以重复执行。
//
// 参数 ctx 是迁移的上下文，每条语句执行前检查是否已取消；tx 是数据库事务。
func (migrator) Migrate(ctx context.Context, tx *sqlite.Tx) error {
	for _, statement := range schemaStatements {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("创建随笔表结构已取消: %w", err)
		}
		if _, err := tx.Execute(statement); err != nil {
			return fmt.Errorf("执行随笔表结构语句: %w", err)
		}
	}
	return nil
}
