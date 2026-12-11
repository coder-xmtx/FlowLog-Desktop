package journal

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/plugins/sqlite"
)

// SQLiteRepository 把随笔存进 SQLite 的 journal_entries 表。
type SQLiteRepository struct {
	// db 是已经打开并完成表结构初始化的数据库连接。
	db *sqlite.DB
}

// 编译期确认 SQLiteRepository 实现了 Repository。
var _ Repository = (*SQLiteRepository)(nil)

// NewSQLiteRepository 用已打开的数据库创建随笔仓库。
//
// 参数 db 是应用启动时打开的 SQLite 连接，journal_entries 表应先由 Migrator 建好。
func NewSQLiteRepository(db *sqlite.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// All 读出全部随笔，按日期倒序、同一天按写入时刻倒序。
//
// 参数 ctx 是查询的上下文。
func (r *SQLiteRepository) All(ctx context.Context) ([]Entry, error) {
	rows, err := r.db.Query(ctx, `SELECT id, entry_date, content, created_at
		FROM journal_entries ORDER BY entry_date DESC, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("读取随笔: %w", err)
	}

	entries := make([]Entry, 0, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) < 4 {
			continue
		}
		entries = append(entries, Entry{
			ID:        columnText(row[0]),
			Date:      columnText(row[1]),
			Content:   columnText(row[2]),
			CreatedAt: secondsTime(columnInt(row[3])),
		})
	}
	return entries, nil
}

// Save 写入或覆盖一条随笔：ID 已存在时更新，否则新增。
//
// 参数 ctx 是写入的上下文；entry 是要保存的随笔。日期必须能按 2006-01-02 解析，
// 正文去掉首尾空白后不能为空；ID 为空时在这里生成，CreatedAt 为零值时用当前时刻。
func (r *SQLiteRepository) Save(ctx context.Context, entry Entry) error {
	if err := validateEntry(entry); err != nil {
		return err
	}

	id := entry.ID
	if id == "" {
		id = utils.NewID()
	}
	createdAt := entry.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	if _, err := r.db.Execute(ctx, `INSERT INTO journal_entries
		(id, entry_date, content, created_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			entry_date = excluded.entry_date,
			content    = excluded.content,
			created_at = excluded.created_at`,
		id, entry.Date, entry.Content, createdAt.Unix()); err != nil {
		return fmt.Errorf("保存随笔: %w", err)
	}
	return nil
}

// Delete 删除指定 ID 的随笔；ID 不存在时不报错。
//
// 参数 ctx 是删除的上下文；id 是要删除的随笔 ID，不能为空。
func (r *SQLiteRepository) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return errors.New("随笔缺少 ID")
	}
	if _, err := r.db.Execute(ctx, `DELETE FROM journal_entries WHERE id = ?`, id); err != nil {
		return fmt.Errorf("删除随笔: %w", err)
	}
	return nil
}

// ReplaceAll 用一个事务整体替换所有随笔，用于从备份恢复。
//
// 参数 ctx 是写入的上下文；entries 是新的全部随笔。先整体校验再写入：
// 任意一条日期非法或正文为空时整个操作失败，数据库保持原样；ID 为空的会生成，
// CreatedAt 为零值的用当前时刻。
func (r *SQLiteRepository) ReplaceAll(ctx context.Context, entries []Entry) error {
	now := time.Now()
	statements := make([]sqlite.Statement, 0, len(entries)+1)
	statements = append(statements, sqlite.Statement{SQL: `DELETE FROM journal_entries`})

	for _, entry := range entries {
		if err := validateEntry(entry); err != nil {
			return err
		}
		id := entry.ID
		if id == "" {
			id = utils.NewID()
		}
		createdAt := entry.CreatedAt
		if createdAt.IsZero() {
			createdAt = now
		}
		statements = append(statements, sqlite.Statement{
			SQL: `INSERT INTO journal_entries (id, entry_date, content, created_at)
				VALUES (?, ?, ?, ?)`,
			Args: []any{id, entry.Date, entry.Content, createdAt.Unix()},
		})
	}

	if _, err := r.db.Transaction(ctx, statements); err != nil {
		return fmt.Errorf("整体替换随笔: %w", err)
	}
	return nil
}

// validateEntry 校验一条随笔：日期必须能按 2006-01-02 解析，正文去空白后不能为空。
//
// 参数 entry 是要写入的随笔。
func validateEntry(entry Entry) error {
	if _, err := utils.ParseDate(entry.Date); err != nil {
		return fmt.Errorf("随笔日期不合法 %q：需要 2006-01-02 格式", entry.Date)
	}
	if strings.TrimSpace(entry.Content) == "" {
		return errors.New("随笔内容为空")
	}
	return nil
}

// secondsTime 把数据库里的 unix 秒还原成时刻；0 表示未记录，返回零值。
//
// 参数 seconds 是 unix 秒。
func secondsTime(seconds int64) time.Time {
	if seconds == 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}

// columnText 把查询结果的一列安全地读成字符串。
//
// 参数 value 是 SQLite 返回的列值，可能是 string、[]byte 或 nil。
func columnText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	}
	return ""
}

// columnInt 把查询结果的一列安全地读成整数（SQLite 的 INTEGER 是 int64）。
//
// 参数 value 是 SQLite 返回的列值，可能是 int64、float64 或 string。
func columnInt(value any) int64 {
	switch typed := value.(type) {
	case int64:
		return typed
	case float64:
		return int64(typed)
	case string:
		var number int64
		fmt.Sscan(typed, &number)
		return number
	}
	return 0
}
