package studylog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/plugins/sqlite"
)

// SQLiteRepository 把学记存进 SQLite 的 study_entries 与 study_points 表。
type SQLiteRepository struct {
	// db 是已经打开并完成表结构初始化的数据库连接。
	db *sqlite.DB
}

// 编译期确认 SQLiteRepository 实现了 Repository。
var _ Repository = (*SQLiteRepository)(nil)

// NewSQLiteRepository 用已打开的数据库创建学记仓库。
//
// 参数 db 是应用启动时打开的 SQLite 连接，学记的表应先由 Migrator 建好。
func NewSQLiteRepository(db *sqlite.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// All 读出全部学记与要点，按日期倒序、同一天按写入时刻正序排列。
//
// 用两条查询完成：先读记录，再读要点并按 entry_id 分回各条记录；要点内部按 position 排序。
// 参数 ctx 是查询的上下文。
func (r *SQLiteRepository) All(ctx context.Context) ([]Entry, error) {
	entryRows, err := r.db.Query(ctx, `SELECT id, entry_date, subject, chapter, section, note, minutes, created_at
		FROM study_entries
		ORDER BY entry_date DESC, created_at ASC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("读取学记: %w", err)
	}

	entries := make([]Entry, 0, len(entryRows.Values))
	indexes := make(map[string]int, len(entryRows.Values))
	for _, row := range entryRows.Values {
		if len(row) < 8 {
			continue
		}
		id := columnText(row[0])
		entries = append(entries, Entry{
			ID:        id,
			Date:      columnText(row[1]),
			Subject:   columnText(row[2]),
			Chapter:   columnText(row[3]),
			Section:   columnText(row[4]),
			Note:      columnText(row[5]),
			Minutes:   int(columnInt(row[6])),
			CreatedAt: secondsTime(columnInt(row[7])),
			Points:    []Point{},
		})
		indexes[id] = len(entries) - 1
	}
	if len(entries) == 0 {
		return entries, nil
	}

	pointRows, err := r.db.Query(ctx, `SELECT entry_id, id, text, done
		FROM study_points
		ORDER BY entry_id, position`)
	if err != nil {
		return nil, fmt.Errorf("读取学记要点: %w", err)
	}
	for _, row := range pointRows.Values {
		if len(row) < 4 {
			continue
		}
		position, ok := indexes[columnText(row[0])]
		if !ok {
			continue
		}
		entries[position].Points = append(entries[position].Points, Point{
			ID:   columnText(row[1]),
			Text: columnText(row[2]),
			Done: columnInt(row[3]) != 0,
		})
	}
	return entries, nil
}

// Save 写入或覆盖一条学记，并整体替换它的要点；两步在同一个事务里完成。
//
// 参数 ctx 是写入的上下文；entry 是要保存的记录。日期必须能按 2006-01-02 解析，
// 科目去掉首尾空白后不能为空；ID 为空的记录与要点在这里生成，CreatedAt 为零值时
// 用当前时刻。调用方如果之后还要用 ID，请在调用前自己填好。
func (r *SQLiteRepository) Save(ctx context.Context, entry Entry) error {
	if err := validateEntry(entry); err != nil {
		return err
	}
	saved := normalizeEntry(entry, time.Now())

	err := r.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute(`DELETE FROM study_points WHERE entry_id = ?`, saved.ID); err != nil {
			return fmt.Errorf("删除旧要点: %w", err)
		}
		if _, err := tx.Execute(`INSERT OR REPLACE INTO study_entries
			(id, entry_date, subject, chapter, section, note, minutes, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			saved.ID, saved.Date, saved.Subject, saved.Chapter, saved.Section,
			saved.Note, saved.Minutes, saved.CreatedAt.Unix()); err != nil {
			return fmt.Errorf("写入学记: %w", err)
		}
		return insertPoints(tx, saved)
	})
	if err != nil {
		return fmt.Errorf("保存学记 %s: %w", saved.ID, err)
	}
	return nil
}

// Delete 删除指定 ID 的学记及其要点。
//
// 参数 ctx 是删除的上下文；entryID 是要删除的记录 ID，不能为空。
// 记录不存在时不报错。
func (r *SQLiteRepository) Delete(ctx context.Context, entryID string) error {
	if strings.TrimSpace(entryID) == "" {
		return errors.New("学记缺少 ID")
	}
	err := r.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		// 外键级联默认开启，这里显式删要点，关掉外键时也不会留下孤儿行。
		if _, err := tx.Execute(`DELETE FROM study_points WHERE entry_id = ?`, entryID); err != nil {
			return fmt.Errorf("删除学记要点: %w", err)
		}
		if _, err := tx.Execute(`DELETE FROM study_entries WHERE id = ?`, entryID); err != nil {
			return fmt.Errorf("删除学记: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("删除学记 %s: %w", entryID, err)
	}
	return nil
}

// DeleteDate 删除某一天的全部学记及其要点；这一天没有记录时不报错。
//
// 参数 ctx 是删除的上下文；date 是要清空的日期，格式 2006-01-02。
func (r *SQLiteRepository) DeleteDate(ctx context.Context, date string) error {
	if _, err := utils.ParseDate(date); err != nil {
		return fmt.Errorf("学记日期不合法 %q：需要 2006-01-02 格式", date)
	}
	err := r.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		// 先删要点再删记录：外键级联默认开启，显式删除保证关掉外键时也不留孤儿。
		if _, err := tx.Execute(`DELETE FROM study_points
			WHERE entry_id IN (SELECT id FROM study_entries WHERE entry_date = ?)`, date); err != nil {
			return fmt.Errorf("删除这一天的学记要点: %w", err)
		}
		if _, err := tx.Execute(`DELETE FROM study_entries WHERE entry_date = ?`, date); err != nil {
			return fmt.Errorf("删除这一天的学记: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("删除 %s 的学记: %w", date, err)
	}
	return nil
}

// ReplaceAll 用一个事务整体替换全部学记，用于从备份恢复。
//
// 参数 ctx 是写入的上下文；entries 是恢复后的全部记录。先整体校验再写：
// 任意一条日期非法或科目为空时整个操作失败，数据库保持原样；ID 为空的记录
// 与要点生成新 ID，CreatedAt 为零值的用当前时刻。
func (r *SQLiteRepository) ReplaceAll(ctx context.Context, entries []Entry) error {
	now := time.Now()
	saved := make([]Entry, len(entries))
	for index, entry := range entries {
		if err := validateEntry(entry); err != nil {
			return fmt.Errorf("第 %d 条: %w", index+1, err)
		}
		saved[index] = normalizeEntry(entry, now)
	}

	err := r.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute(`DELETE FROM study_points`); err != nil {
			return fmt.Errorf("清空学记要点: %w", err)
		}
		if _, err := tx.Execute(`DELETE FROM study_entries`); err != nil {
			return fmt.Errorf("清空学记: %w", err)
		}
		for _, entry := range saved {
			if _, err := tx.Execute(`INSERT INTO study_entries
				(id, entry_date, subject, chapter, section, note, minutes, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				entry.ID, entry.Date, entry.Subject, entry.Chapter, entry.Section,
				entry.Note, entry.Minutes, entry.CreatedAt.Unix()); err != nil {
				return fmt.Errorf("恢复学记 %s: %w", entry.ID, err)
			}
			if err := insertPoints(tx, entry); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("整体替换学记: %w", err)
	}
	return nil
}

// validateEntry 校验一条学记：日期必须能按 2006-01-02 解析，科目去空白后不能为空。
//
// 参数 entry 是要写入的记录。
func validateEntry(entry Entry) error {
	if _, err := utils.ParseDate(entry.Date); err != nil {
		return fmt.Errorf("学记日期不合法 %q：需要 2006-01-02 格式", entry.Date)
	}
	if strings.TrimSpace(entry.Subject) == "" {
		return errors.New("学记科目不能为空")
	}
	return nil
}

// normalizeEntry 返回补好 ID 与写入时刻的副本，不修改调用方传入的记录。
//
// 参数 entry 是待写入的记录；now 是 CreatedAt 为零值时使用的时刻。
func normalizeEntry(entry Entry, now time.Time) Entry {
	if entry.ID == "" {
		entry.ID = utils.NewID()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = now
	}
	points := make([]Point, len(entry.Points))
	copy(points, entry.Points)
	for index := range points {
		if points[index].ID == "" {
			points[index].ID = utils.NewID()
		}
	}
	entry.Points = points
	return entry
}

// insertPoints 按数组顺序把要点写进事务，position 就是数组下标。
//
// 参数 tx 是已经写入记录的事务；entry 是带 ID 的记录。
func insertPoints(tx *sqlite.Tx, entry Entry) error {
	for position, point := range entry.Points {
		if _, err := tx.Execute(`INSERT INTO study_points
			(id, entry_id, text, done, position) VALUES (?, ?, ?, ?, ?)`,
			point.ID, entry.ID, point.Text, boolInt(point.Done), position); err != nil {
			return fmt.Errorf("写入第 %d 条要点: %w", position+1, err)
		}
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

// boolInt 把布尔值写成 SQLite 的 0 / 1。
//
// 参数 value 是要转换的布尔值。
func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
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
