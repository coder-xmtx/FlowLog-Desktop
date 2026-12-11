package settings

import "context"

// Repository 是设置的持久化接口；service 只依赖它，SQLite 实现在 sqlite_repo.go。
type Repository interface {
	// Load 读出应用设置；库里还没有数据时返回 Default()。
	//
	// 参数 ctx 是查询的上下文，用于取消与超时控制。
	Load(ctx context.Context) (Settings, error)
	// Save 用 value 整体覆盖应用设置。
	//
	// 参数 ctx 是写入的上下文，用于取消与超时控制；value 是新的设置，
	// 实现会在写库前调用 Normalize 收敛越界字段。
	Save(ctx context.Context, value Settings) error
}
