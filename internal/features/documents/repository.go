package documents

import (
	"context"
	"time"
)

// Repository 是文稿数据的持久化接口，由 sqlite_repo.go 实现。
//
// 接口不依赖界面与 SQL：service 只按业务语义读写仓库与已链接文件，测试时可
// 换成内存实现。所有时间字段一律存 Unix 秒，路径一律存绝对路径。
type Repository interface {
	// Vaults 返回全部仓库，按添加时间从早到晚排列。
	//
	// 参数 ctx 用于取消/超时控制。
	Vaults(ctx context.Context) ([]Vault, error)
	// AddVault 添加一个仓库；同一路径重复添加时返回表示重复的错误。
	//
	// 参数 ctx 用于取消/超时控制；vault 是要添加的仓库（Path 会规范化成绝对路径）。
	AddVault(ctx context.Context, vault Vault) error
	// RemoveVault 按 ID 删除仓库记录；ID 不存在时不算错误。
	//
	// 参数 ctx 用于取消/超时控制；id 是仓库主键。
	RemoveVault(ctx context.Context, id string) error
	// Links 返回全部已链接文件，按添加时间从早到晚排列。
	//
	// 参数 ctx 用于取消/超时控制。
	Links(ctx context.Context) ([]LinkedFile, error)
	// AddLink 添加一个已链接文件；同一路径重复链接时返回表示重复的错误。
	//
	// 参数 ctx 用于取消/超时控制；link 是要添加的链接（Path 会规范化成绝对路径）。
	AddLink(ctx context.Context, link LinkedFile) error
	// RemoveLink 按 ID 删除链接记录；ID 不存在时不算错误。
	//
	// 参数 ctx 用于取消/超时控制；id 是链接主键。
	RemoveLink(ctx context.Context, id string) error
	// TouchLink 更新一条链接的最近打开时间。
	//
	// 参数 ctx 用于取消/超时控制；id 是链接主键；at 是最近打开时刻。
	TouchLink(ctx context.Context, id string, at time.Time) error
	// ReplaceAll 用给定内容整体替换仓库与链接（备份恢复用）。
	//
	// 参数 ctx 用于取消/超时控制；vaults 与 links 是替换后的完整列表，
	// 传空切片表示清空。整个替换在同一个事务里完成。
	ReplaceAll(ctx context.Context, vaults []Vault, links []LinkedFile) error
}
