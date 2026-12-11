package documents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// sqliteConstraintCode 是 SQLite 约束冲突（SQLITE_CONSTRAINT）的主结果码。
const sqliteConstraintCode = 19

// 重复添加时的错误：service 直接把它们当提示文案展示，所以写成中文。
var (
	// errVaultExists 表示同一个文件夹已经添加为仓库。
	errVaultExists = errors.New("这个文件夹已经添加过仓库")
	// errLinkExists 表示同一个文件已经链接过。
	errLinkExists = errors.New("这个文件已经添加过链接")
)

// SQL 语句集中放这里，避免各方法里散落字符串拼接。
const (
	// selectVaultsSQL 按添加时间从早到晚读全部仓库。
	selectVaultsSQL = `SELECT id, path, name, added_at FROM doc_vaults ORDER BY added_at, name, id`
	// insertVaultSQL 写入一个仓库。
	insertVaultSQL = `INSERT INTO doc_vaults (id, path, name, added_at) VALUES (?, ?, ?, ?)`
	// deleteVaultSQL 按 ID 删除仓库。
	deleteVaultSQL = `DELETE FROM doc_vaults WHERE id = ?`
	// selectLinksSQL 按添加时间从早到晚读全部已链接文件。
	selectLinksSQL = `SELECT id, path, added_at, last_opened_at FROM doc_links ORDER BY added_at, path, id`
	// insertLinkSQL 写入一条链接。
	insertLinkSQL = `INSERT INTO doc_links (id, path, added_at, last_opened_at) VALUES (?, ?, ?, ?)`
	// deleteLinkSQL 按 ID 删除链接。
	deleteLinkSQL = `DELETE FROM doc_links WHERE id = ?`
	// touchLinkSQL 更新链接的最近打开时间。
	touchLinkSQL = `UPDATE doc_links SET last_opened_at = ? WHERE id = ?`
)

// SQLiteRepository 是用 SQLite 实现的数据仓库，不依赖界面。
type SQLiteRepository struct {
	// db 是已经打开并完成表结构初始化的数据库连接。
	db *sqlite.DB
}

// NewSQLiteRepository 创建基于 SQLite 的文稿数据仓库。
//
// 参数 db 是已经打开并执行过 Migrator 的数据库连接；为空时方法会返回错误。
func NewSQLiteRepository(db *sqlite.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// Vaults 返回全部仓库，按添加时间从早到晚排列。
//
// 参数 ctx 用于取消/超时控制。
func (r *SQLiteRepository) Vaults(ctx context.Context) ([]Vault, error) {
	if r.db == nil {
		return nil, errors.New("文稿数据库未打开")
	}
	rows, err := r.db.Query(ctx, selectVaultsSQL)
	if err != nil {
		return nil, fmt.Errorf("读取仓库列表: %w", err)
	}
	vaults := make([]Vault, 0, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) < 4 {
			continue
		}
		vaults = append(vaults, Vault{
			ID:      rowText(row[0]),
			Path:    rowText(row[1]),
			Name:    rowText(row[2]),
			AddedAt: secondsToTime(rowInt(row[3])),
		})
	}
	return vaults, nil
}

// AddVault 添加一个仓库，路径重复时返回 errVaultExists。
//
// 参数 ctx 用于取消/超时控制；vault 是要添加的仓库，Path 会先规范化成绝对路径。
func (r *SQLiteRepository) AddVault(ctx context.Context, vault Vault) error {
	if r.db == nil {
		return errors.New("文稿数据库未打开")
	}
	path, err := NormalizePath(vault.Path)
	if err != nil {
		return fmt.Errorf("添加仓库: %w", err)
	}
	_, err = r.db.Execute(ctx, insertVaultSQL,
		vault.ID, path, vault.Name, timeToSeconds(vault.AddedAt))
	if err != nil {
		if isConstraint(err) {
			return errVaultExists
		}
		return fmt.Errorf("添加仓库: %w", err)
	}
	return nil
}

// RemoveVault 按 ID 删除仓库记录，ID 不存在时什么也不做。
//
// 参数 ctx 用于取消/超时控制；id 是仓库主键。
func (r *SQLiteRepository) RemoveVault(ctx context.Context, id string) error {
	if r.db == nil {
		return errors.New("文稿数据库未打开")
	}
	if _, err := r.db.Execute(ctx, deleteVaultSQL, id); err != nil {
		return fmt.Errorf("移除仓库: %w", err)
	}
	return nil
}

// Links 返回全部已链接文件，按添加时间从早到晚排列。
//
// 参数 ctx 用于取消/超时控制。
func (r *SQLiteRepository) Links(ctx context.Context) ([]LinkedFile, error) {
	if r.db == nil {
		return nil, errors.New("文稿数据库未打开")
	}
	rows, err := r.db.Query(ctx, selectLinksSQL)
	if err != nil {
		return nil, fmt.Errorf("读取已链接文件列表: %w", err)
	}
	links := make([]LinkedFile, 0, len(rows.Values))
	for _, row := range rows.Values {
		if len(row) < 4 {
			continue
		}
		links = append(links, LinkedFile{
			ID:           rowText(row[0]),
			Path:         rowText(row[1]),
			AddedAt:      secondsToTime(rowInt(row[2])),
			LastOpenedAt: secondsToTime(rowInt(row[3])),
		})
	}
	return links, nil
}

// AddLink 添加一条链接，路径重复时返回 errLinkExists。
//
// 参数 ctx 用于取消/超时控制；link 是要添加的链接，Path 会先规范化成绝对路径。
func (r *SQLiteRepository) AddLink(ctx context.Context, link LinkedFile) error {
	if r.db == nil {
		return errors.New("文稿数据库未打开")
	}
	path, err := NormalizePath(link.Path)
	if err != nil {
		return fmt.Errorf("链接文件: %w", err)
	}
	_, err = r.db.Execute(ctx, insertLinkSQL,
		link.ID, path, timeToSeconds(link.AddedAt), timeToSeconds(link.LastOpenedAt))
	if err != nil {
		if isConstraint(err) {
			return errLinkExists
		}
		return fmt.Errorf("链接文件: %w", err)
	}
	return nil
}

// RemoveLink 按 ID 删除链接记录，ID 不存在时什么也不做。
//
// 参数 ctx 用于取消/超时控制；id 是链接主键。
func (r *SQLiteRepository) RemoveLink(ctx context.Context, id string) error {
	if r.db == nil {
		return errors.New("文稿数据库未打开")
	}
	if _, err := r.db.Execute(ctx, deleteLinkSQL, id); err != nil {
		return fmt.Errorf("取消链接: %w", err)
	}
	return nil
}

// TouchLink 更新一条链接的最近打开时间。
//
// 参数 ctx 用于取消/超时控制；id 是链接主键；at 是最近打开时刻。
func (r *SQLiteRepository) TouchLink(ctx context.Context, id string, at time.Time) error {
	if r.db == nil {
		return errors.New("文稿数据库未打开")
	}
	if _, err := r.db.Execute(ctx, touchLinkSQL, timeToSeconds(at), id); err != nil {
		return fmt.Errorf("更新链接打开时间: %w", err)
	}
	return nil
}

// ReplaceAll 在同一个事务里清空并重写仓库与链接（备份恢复用）。
//
// 参数 ctx 用于取消/超时控制；vaults 与 links 是替换后的完整列表，传空切片
// 表示清空；任一条写入失败时整个事务回滚，数据库保持原样。
func (r *SQLiteRepository) ReplaceAll(ctx context.Context, vaults []Vault, links []LinkedFile) error {
	if r.db == nil {
		return errors.New("文稿数据库未打开")
	}
	err := r.db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		if _, err := tx.Execute(`DELETE FROM doc_vaults`); err != nil {
			return fmt.Errorf("清空仓库: %w", err)
		}
		if _, err := tx.Execute(`DELETE FROM doc_links`); err != nil {
			return fmt.Errorf("清空已链接文件: %w", err)
		}
		for _, vault := range vaults {
			path, err := NormalizePath(vault.Path)
			if err != nil {
				return fmt.Errorf("恢复仓库 %s: %w", vault.Path, err)
			}
			if _, err := tx.Execute(insertVaultSQL,
				vault.ID, path, vault.Name, timeToSeconds(vault.AddedAt)); err != nil {
				return fmt.Errorf("恢复仓库 %s: %w", vault.Path, err)
			}
		}
		for _, link := range links {
			path, err := NormalizePath(link.Path)
			if err != nil {
				return fmt.Errorf("恢复已链接文件 %s: %w", link.Path, err)
			}
			if _, err := tx.Execute(insertLinkSQL,
				link.ID, path, timeToSeconds(link.AddedAt), timeToSeconds(link.LastOpenedAt)); err != nil {
				return fmt.Errorf("恢复已链接文件 %s: %w", link.Path, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("替换文稿数据: %w", err)
	}
	return nil
}

// timeToSeconds 把时刻转成 Unix 秒；零值写成 0。
func timeToSeconds(at time.Time) int64 {
	if at.IsZero() {
		return 0
	}
	return at.Unix()
}

// secondsToTime 把 Unix 秒转回本地时刻；0 表示零值。
func secondsToTime(seconds int64) time.Time {
	if seconds == 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}

// rowText 把查询结果里的一列读成字符串，类型不符时返回空字符串。
func rowText(value any) string {
	text, _ := value.(string)
	return text
}

// rowInt 把查询结果里的一列读成整数，类型不符时返回 0。
func rowInt(value any) int64 {
	switch number := value.(type) {
	case int64:
		return number
	case float64:
		return int64(number)
	}
	return 0
}

// isConstraint 报告错误是不是 SQLite 的约束冲突（例如路径重复添加）。
func isConstraint(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code == sqliteConstraintCode
}
