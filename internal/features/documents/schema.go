package documents

import (
	"context"
	"fmt"

	"flowlog-desktop/internal/shared/database"

	"github.com/egoist/mygo/plugins/sqlite"
)

// 文稿功能的两张表（与设计文档 §4 一致）：
//
//	doc_vaults  用户添加的仓库文件夹
//	doc_links   链接到 FlowLog 的外部单个 Markdown 文件
//
// 时间存 Unix 秒；路径存绝对路径，唯一约束保证同一个文件夹/文件不会被
// 重复添加。

// migrator 是 documents 功能的表结构初始化器。
type migrator struct{}

// Name 返回 feature 名，用于数据库初始化时的错误信息。
func (migrator) Name() string { return "documents" }

// Migrate 在事务里创建仓库表与链接表，可以重复执行。
//
// 参数 ctx 用于在开始前检查取消/超时；tx 是启动时数据库初始化所在的事务。
func (migrator) Migrate(ctx context.Context, tx *sqlite.Tx) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	statements := []string{
		`CREATE TABLE IF NOT EXISTS doc_vaults (
			id TEXT PRIMARY KEY,
			path TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			added_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS doc_links (
			id TEXT PRIMARY KEY,
			path TEXT NOT NULL UNIQUE,
			added_at INTEGER NOT NULL,
			last_opened_at INTEGER NOT NULL DEFAULT 0
		)`,
	}
	for index, statement := range statements {
		if _, err := tx.Execute(statement); err != nil {
			return fmt.Errorf("第 %d 条建表语句: %w", index+1, err)
		}
	}
	return nil
}

// Migrator 返回 documents 功能的表结构初始化器，供 app 启动时注入数据库。
func Migrator() database.Migrator {
	return migrator{}
}
