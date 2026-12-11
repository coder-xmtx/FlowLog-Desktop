package todo

import "context"

// Repository 是待办的存取接口：只负责读写待办，不暴露任何 SQL 细节。
//
// 内存里的状态由 Service 持有；该接口的每个方法都在调用时访问数据库，
// 参数 ctx 是本次操作的上下文，取消时应当尽快返回。
type Repository interface {
	// All 返回全部待办，按 done、重要级、创建时间的数据库顺序排列。
	//
	// 参数 ctx 是本次查询的上下文。空库返回空切片而不是 nil。
	All(ctx context.Context) ([]Todo, error)

	// Save 新增或覆盖一条待办；ID 已存在时整体替换该行。
	//
	// 参数 ctx 是本次写入的上下文；参数 todo 的 ID 为空时自动生成，标题去掉
	// 首尾空白后不能为空，DueOn 为空或 "2006-01-02" 格式。
	Save(ctx context.Context, todo Todo) error

	// Delete 删除指定 ID 的待办；ID 不存在时不算错误。
	//
	// 参数 ctx 是本次写入的上下文；参数 id 是待办主键。
	Delete(ctx context.Context, id string) error

	// DeleteMany 在一个事务里删除多个待办。
	//
	// 参数 ctx 是本次写入的上下文；参数 ids 是要删除的主键，空切片时什么
	// 都不做。全部删除要么一起成功，要么一起回滚。
	DeleteMany(ctx context.Context, ids []string) error

	// ReplaceAll 用一个事务整体替换全部待办，用于撤销与备份恢复。
	//
	// 参数 ctx 是本次写入的上下文；参数 todos 是替换后的全部待办。为空时
	// 清空表。先校验全部条目，再删除旧数据写入新数据。
	ReplaceAll(ctx context.Context, todos []Todo) error
}
