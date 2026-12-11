package settings

import (
	"context"
	"fmt"

	"flowlog-desktop/internal/shared/database"

	"github.com/egoist/mygo/plugins/sqlite"
)

// schemaStatements 是设置的表结构，使用 IF NOT EXISTS，可以重复执行。
//
// 设置只有一行：id 固定为 1，用 CHECK 约束保证不会出现第二行；其余列在
// 插入时省略，取列上的默认值。
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS settings (
		id              INTEGER PRIMARY KEY CHECK (id = 1),
		display_name    TEXT NOT NULL DEFAULT '',
		theme           TEXT NOT NULL DEFAULT 'dark',
		language        TEXT NOT NULL DEFAULT 'zh-Hans',
		onboarding_done INTEGER NOT NULL DEFAULT 0,
		auto_backup     INTEGER NOT NULL DEFAULT 1,
		backup_keep     INTEGER NOT NULL DEFAULT 14
	)`,
	// 先插默认行再读，能保证 Load 一定读到一行完整数据；
	// OR IGNORE 让迁移重复执行时不会覆盖用户已经保存的设置。
	`INSERT OR IGNORE INTO settings (id) VALUES (1)`,
}

// migrator 是 settings 的表结构初始化器。
type migrator struct{}

// 编译期确认 migrator 实现了 database.Migrator。
var _ database.Migrator = migrator{}

// Migrator 返回设置的表结构初始化器，由 shared/database 在启动时统一执行。
//
// 返回的初始化器会创建单行 settings 表，并写入 id=1 的默认行。
func Migrator() database.Migrator {
	return migrator{}
}

// Name 返回 feature 名，用于迁移错误信息与日志。
func (migrator) Name() string {
	return "settings"
}

// Migrate 在事务里创建 settings 表并补上默认行；可以重复执行。
//
// 参数 ctx 是迁移的上下文，每条语句执行前检查是否已取消；tx 是数据库事务。
func (migrator) Migrate(ctx context.Context, tx *sqlite.Tx) error {
	for _, statement := range schemaStatements {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("创建设置表结构已取消: %w", err)
		}
		if _, err := tx.Execute(statement); err != nil {
			return fmt.Errorf("执行设置表结构语句: %w", err)
		}
	}
	return nil
}
