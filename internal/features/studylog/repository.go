package studylog

import "context"

// Repository 是学记的持久化接口；service 只依赖它，具体实现见 SQLiteRepository。
type Repository interface {
	// All 返回全部学记与要点，按日期倒序、同一天按写入时刻正序排列。
	//
	// 参数 ctx 是查询的上下文。
	All(ctx context.Context) ([]Entry, error)
	// Save 写入或覆盖一条学记：ID 已存在时更新，否则新增；要点整体替换。
	//
	// 参数 ctx 是写入的上下文；entry 是要保存的记录，日期必须能按 2006-01-02 解析，
	// 科目去掉首尾空白后不能为空。ID 为空的记录与要点由实现生成 ID，
	// CreatedAt 为零值时用当前时刻。一次保存是一个事务，不会留下半条记录。
	Save(ctx context.Context, entry Entry) error
	// Delete 删除指定 ID 的学记及其要点；ID 不存在时不报错。
	//
	// 参数 ctx 是删除的上下文；entryID 是要删除的记录 ID。
	Delete(ctx context.Context, entryID string) error
	// DeleteDate 删除某一天的全部学记及其要点；这一天没有记录时不报错。
	//
	// 参数 ctx 是删除的上下文；date 是要清空的日期，格式 2006-01-02。
	DeleteDate(ctx context.Context, date string) error
	// ReplaceAll 用一个事务整体替换全部学记，用于从备份恢复。
	//
	// 参数 ctx 是写入的上下文；entries 是恢复后的全部记录。先整体校验再写入：
	// 任意一条日期非法或科目为空时整个操作失败，数据库保持原样。
	ReplaceAll(ctx context.Context, entries []Entry) error
}
