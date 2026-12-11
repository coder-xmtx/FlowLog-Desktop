package journal

import "context"

// Repository 是随笔的持久化接口；service 只依赖它，具体实现见 SQLiteRepository。
type Repository interface {
	// All 返回全部随笔，按日期倒序、同一天按写入时刻倒序。
	//
	// 参数 ctx 是查询的上下文。
	All(ctx context.Context) ([]Entry, error)
	// Save 写入或覆盖一条随笔：ID 已存在时更新，否则新增。
	//
	// 参数 ctx 是写入的上下文；entry 是要保存的随笔，日期必须合法、正文不能为空。
	Save(ctx context.Context, entry Entry) error
	// Delete 删除指定 ID 的随笔；ID 不存在时不报错。
	//
	// 参数 ctx 是删除的上下文；id 是要删除的随笔 ID。
	Delete(ctx context.Context, id string) error
	// ReplaceAll 用 entries 整体替换所有随笔，用于从备份恢复。
	//
	// 参数 ctx 是写入的上下文；entries 是新的全部随笔，ID 为空时由实现生成。
	ReplaceAll(ctx context.Context, entries []Entry) error
}
