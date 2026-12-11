package todo

import (
	"context"
	"fmt"

	"flowlog-desktop/internal/shared/database"

	"github.com/egoist/mygo/plugins/sqlite"
)

// schemaStatements 是待办的表与索引，全部使用 IF NOT EXISTS，可以按顺序重复执行。
//
// 表结构见设计文档 §4：todos 的每列含义如下。
//
//	id TEXT PRIMARY KEY         随机十六进制主键
//	title TEXT NOT NULL         标题，非空
//	done INTEGER DEFAULT 0      0 未完成 / 1 已完成
//	priority INTEGER DEFAULT 0  重要级枚举值（0 未设置 … 3 高）
//	due_on TEXT DEFAULT ''      截止日期 "2006-01-02"，空表示没有
//	created_at INTEGER NOT NULL 创建时刻的 unix 秒
//	done_at INTEGER DEFAULT 0   完成时刻的 unix 秒，0 表示未完成
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS todos (
		id         TEXT PRIMARY KEY,
		title      TEXT NOT NULL,
		done       INTEGER NOT NULL DEFAULT 0,
		priority   INTEGER NOT NULL DEFAULT 0,
		due_on     TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL,
		done_at    INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS todos_by_state ON todos(done, priority DESC, due_on)`,
}

// migrator 是待办的表结构初始化器。
type migrator struct{}

// 编译期确认 migrator 实现了 database.Migrator。
var _ database.Migrator = migrator{}

// Migrator 返回待办的表结构初始化器，由 shared/database 在启动时统一执行。
func Migrator() database.Migrator {
	return migrator{}
}

// Name 返回 feature 名，用于迁移错误信息与日志。
func (migrator) Name() string {
	return "todo"
}

// Migrate 在事务里创建 todos 表与按状态排序的索引；可以重复执行。
//
// 参数 ctx 是迁移的上下文，每条语句执行前检查是否已取消；tx 是数据库事务。
func (migrator) Migrate(ctx context.Context, tx *sqlite.Tx) error {
	for _, statement := range schemaStatements {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("创建待办表结构已取消: %w", err)
		}
		if _, err := tx.Execute(statement); err != nil {
			return fmt.Errorf("执行待办表结构语句: %w", err)
		}
	}
	return nil
}
