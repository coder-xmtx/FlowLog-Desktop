package todo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/plugins/sqlite"
)

// SQLiteRepository 用 SQLite 的 todos 表保存待办。
type SQLiteRepository struct {
	// db 是已经打开并完成表结构初始化的数据库连接；仓库不负责关闭它。
	db *sqlite.DB
}

// 编译期确认 SQLiteRepository 实现了 Repository。
var _ Repository = (*SQLiteRepository)(nil)

// NewSQLiteRepository 创建待办仓库。
//
// 参数 db 是已经打开并执行过表结构初始化的数据库连接；仓库只借用它，不负责
// 关闭。传入 nil 时会在第一次使用时出错，因此调用方应保证连接有效。
func NewSQLiteRepository(db *sqlite.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// All 读出全部待办。
//
// 参数 ctx 是本次查询的上下文。结果按 done ASC、priority DESC、
// created_at DESC 排列；Service 会用 Sort 重新排序，这里保持与索引一致。
func (repository *SQLiteRepository) All(ctx context.Context) ([]Todo, error) {
	rows, err := repository.db.Query(ctx, `SELECT id, title, done, priority, due_on, created_at, done_at
		FROM todos ORDER BY done ASC, priority DESC, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("读取待办: %w", err)
	}
	todos := make([]Todo, 0, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) < 7 {
			continue
		}
		todos = append(todos, Todo{
			ID:        columnText(row[0]),
			Title:     columnText(row[1]),
			Done:      columnInt(row[2]) != 0,
			Priority:  normalizedPriority(Priority(columnInt(row[3]))),
			DueOn:     columnText(row[4]),
			CreatedAt: timeFromUnix(columnInt(row[5])),
			DoneAt:    timeFromUnix(columnInt(row[6])),
		})
	}
	return todos, nil
}

// Save 新增或覆盖一条待办。
//
// 参数 ctx 是本次写入的上下文；参数 todo 是要保存的待办。保存前会校验并
// 规范化：标题去掉首尾空白后不能为空，DueOn 必须能解析成 "2006-01-02"，
// 未定义的重要级收敛为 PriorityNone。时间存 unix 秒，零值存 0。
func (repository *SQLiteRepository) Save(ctx context.Context, todo Todo) error {
	normalized, err := normalizeTodoForSave(todo)
	if err != nil {
		return err
	}
	if _, err := repository.db.Execute(ctx, insertTodoSQL, insertTodoArgs(normalized)...); err != nil {
		return fmt.Errorf("保存待办: %w", err)
	}
	return nil
}

// Delete 删除指定 ID 的待办。
//
// 参数 ctx 是本次写入的上下文；参数 id 是待办主键。ID 不存在时不算错误。
func (repository *SQLiteRepository) Delete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("待办 ID 不能为空")
	}
	if _, err := repository.db.Execute(ctx, `DELETE FROM todos WHERE id = ?`, id); err != nil {
		return fmt.Errorf("删除待办: %w", err)
	}
	return nil
}

// DeleteMany 在一个事务里删除多个待办。
//
// 参数 ctx 是本次写入的上下文；参数 ids 是待办主键列表。空列表或只含空
// 字符串时不做任何事；重复 ID 只删一次（SQLite 的 DELETE 天然幂等）。
func (repository *SQLiteRepository) DeleteMany(ctx context.Context, ids []string) error {
	statements := make([]sqlite.Statement, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		statements = append(statements, sqlite.Statement{SQL: `DELETE FROM todos WHERE id = ?`, Args: []any{id}})
	}
	if len(statements) == 0 {
		return nil
	}
	if _, err := repository.db.Transaction(ctx, statements); err != nil {
		return fmt.Errorf("批量删除待办: %w", err)
	}
	return nil
}

// ReplaceAll 用一个事务整体替换全部待办。
//
// 参数 ctx 是本次写入的上下文；参数 todos 是替换后的全部待办，为空时清空
// 表。先校验全部条目，全部合法后才在一个事务里删除旧行、写入新行。
func (repository *SQLiteRepository) ReplaceAll(ctx context.Context, todos []Todo) error {
	normalized := make([]Todo, len(todos))
	for index, todo := range todos {
		item, err := normalizeTodoForSave(todo)
		if err != nil {
			return fmt.Errorf("第 %d 条待办: %w", index+1, err)
		}
		normalized[index] = item
	}

	statements := make([]sqlite.Statement, 0, len(normalized)+1)
	statements = append(statements, sqlite.Statement{SQL: `DELETE FROM todos`})
	for _, todo := range normalized {
		statements = append(statements, sqlite.Statement{SQL: insertTodoSQL, Args: insertTodoArgs(todo)})
	}
	if _, err := repository.db.Transaction(ctx, statements); err != nil {
		return fmt.Errorf("替换全部待办: %w", err)
	}
	return nil
}

// insertTodoSQL 是新增或覆盖一条待办的语句。
const insertTodoSQL = `INSERT OR REPLACE INTO todos
	(id, title, done, priority, due_on, created_at, done_at)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

// insertTodoArgs 返回 insertTodoSQL 的参数，顺序与列名一致。
func insertTodoArgs(todo Todo) []any {
	return []any{
		todo.ID,
		todo.Title,
		boolInt(todo.Done),
		int(todo.Priority),
		todo.DueOn,
		unixSeconds(todo.CreatedAt),
		unixSeconds(todo.DoneAt),
	}
}

// normalizeTodoForSave 校验并规范化要写入的待办，返回可存库的副本。
//
// 规则：ID 去空白后为空时生成一个随机 ID；标题去空白后不能为空；DueOn 为空
// 或能解析成 "2006-01-02"（存统一格式）；未定义的重要级收敛成 PriorityNone。
func normalizeTodoForSave(todo Todo) (Todo, error) {
	todo.ID = strings.TrimSpace(todo.ID)
	if todo.ID == "" {
		todo.ID = utils.NewID()
	}
	todo.Title = strings.TrimSpace(todo.Title)
	if todo.Title == "" {
		return Todo{}, fmt.Errorf("待办标题不能为空")
	}
	todo.DueOn = strings.TrimSpace(todo.DueOn)
	if todo.DueOn != "" {
		dueDate, err := utils.ParseDate(todo.DueOn)
		if err != nil {
			return Todo{}, fmt.Errorf("截止日期 %q 不是 2006-01-02 格式", todo.DueOn)
		}
		todo.DueOn = dueDate.Format(utils.DateLayout)
	}
	todo.Priority = normalizedPriority(todo.Priority)
	return todo, nil
}

// unixSeconds 把时刻换算成数据库里保存的 unix 秒；零值保存为 0。
//
// 参数 moment 是要换算的时刻。
func unixSeconds(moment time.Time) int64 {
	if moment.IsZero() {
		return 0
	}
	return moment.Unix()
}

// timeFromUnix 把数据库里的 unix 秒还原成时刻；0 还原成零值。
//
// 参数 seconds 是从数据库读出的秒数。
func timeFromUnix(seconds int64) time.Time {
	if seconds == 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}

// boolInt 把布尔值写成 SQLite 的 0 / 1。
//
// 参数 value 是要写入的布尔值。
func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// columnText 把查询结果安全地读成字符串。
//
// 参数 value 是 sqlite.Rows 里的一个值（可能是 string、[]byte 或 nil）。
func columnText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	}
	return ""
}

// columnInt 把查询结果安全地读成整数（SQLite 的 INTEGER 是 int64）。
//
// 参数 value 是 sqlite.Rows 里的一个值。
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
