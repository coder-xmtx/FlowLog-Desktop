package studylog

import (
	"context"
	"fmt"

	"flowlog-desktop/internal/shared/database"

	"github.com/egoist/mygo/plugins/sqlite"
)

// schemaStatements 是学记的表与索引，全部使用 IF NOT EXISTS，可以按顺序重复执行。
//
// 表结构见设计文档 §4：study_entries 存记录本身，study_points 存要点，
// 要点通过外键跟随记录级联删除，position 保留要点在编辑器里的顺序。
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS study_entries (
		id         TEXT PRIMARY KEY,
		entry_date TEXT NOT NULL,
		subject    TEXT NOT NULL,
		chapter    TEXT NOT NULL DEFAULT '',
		section    TEXT NOT NULL DEFAULT '',
		note       TEXT NOT NULL DEFAULT '',
		minutes    INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS study_entries_by_date
		ON study_entries(entry_date, created_at)`,
	`CREATE TABLE IF NOT EXISTS study_points (
		id       TEXT PRIMARY KEY,
		entry_id TEXT NOT NULL REFERENCES study_entries(id) ON DELETE CASCADE,
		text     TEXT NOT NULL,
		done     INTEGER NOT NULL DEFAULT 0,
		position INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS study_points_by_entry
		ON study_points(entry_id, position)`,
}

// migrator 是学记的表结构初始化器。
type migrator struct{}

// 编译期确认 migrator 实现了 database.Migrator。
var _ database.Migrator = migrator{}

// Migrator 返回学记的表结构初始化器，由 shared/database 在启动时统一执行。
func Migrator() database.Migrator {
	return migrator{}
}

// Name 返回 feature 名，用于迁移错误信息与日志。
func (migrator) Name() string {
	return "studylog"
}

// Migrate 在事务里创建学记的两张表与两个索引；可以重复执行。
//
// 参数 ctx 是迁移的上下文，每条语句执行前检查是否已取消；tx 是数据库事务。
func (migrator) Migrate(ctx context.Context, tx *sqlite.Tx) error {
	for _, statement := range schemaStatements {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("创建学记表结构已取消: %w", err)
		}
		if _, err := tx.Execute(statement); err != nil {
			return fmt.Errorf("执行学记表结构语句: %w", err)
		}
	}
	return nil
}
