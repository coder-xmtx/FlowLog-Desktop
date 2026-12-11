package settings

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/plugins/sqlite"
)

// SQLiteRepository 把设置存进 SQLite 的 settings 表。
type SQLiteRepository struct {
	// db 是已经打开并完成表结构初始化的数据库连接。
	db *sqlite.DB
}

// 编译期确认 SQLiteRepository 实现了 Repository。
var _ Repository = (*SQLiteRepository)(nil)

// NewSQLiteRepository 用已打开的数据库创建设置仓库。
//
// 参数 db 是应用启动时打开的 SQLite 连接，settings 表应先由 Migrator 建好
// 并写入 id=1 的默认行。
func NewSQLiteRepository(db *sqlite.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// Load 读出 id=1 的那一行设置；行不存在时返回 Default()，返回值都经过 Normalize。
//
// 参数 ctx 是查询的上下文。
func (repository *SQLiteRepository) Load(ctx context.Context) (Settings, error) {
	rows, err := repository.db.Query(ctx, `SELECT display_name, theme, language,
		onboarding_done, auto_backup, backup_keep FROM settings WHERE id = 1`)
	if err != nil {
		return Default(), fmt.Errorf("读取设置: %w", err)
	}
	if len(rows.Values) == 0 {
		return Default(), nil
	}

	row := rows.Values[0]
	loaded := Settings{
		DisplayName:    columnText(row[0]),
		Theme:          ParseTheme(columnText(row[1])),
		Language:       ParseLanguage(columnText(row[2])),
		OnboardingDone: columnInt(row[3]) != 0,
		AutoBackup:     columnInt(row[4]) != 0,
		BackupKeep:     int(columnInt(row[5])),
	}
	return Normalize(loaded), nil
}

// Save 用 value 整体覆盖 id=1 的那一行设置；写库前先 Normalize。
//
// 参数 ctx 是写入的上下文；value 是新的设置。时间类字段没有，单行一次写入即完成。
func (repository *SQLiteRepository) Save(ctx context.Context, value Settings) error {
	value = Normalize(value)
	if _, err := repository.db.Execute(ctx, `INSERT OR REPLACE INTO settings
		(id, display_name, theme, language, onboarding_done, auto_backup, backup_keep)
		VALUES (1, ?, ?, ?, ?, ?, ?)`,
		value.DisplayName,
		string(value.Theme),
		string(value.Language),
		boolInt(value.OnboardingDone),
		boolInt(value.AutoBackup),
		value.BackupKeep,
	); err != nil {
		return fmt.Errorf("保存设置: %w", err)
	}
	return nil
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

// boolInt 把布尔值写成 SQLite 的 0 / 1。
//
// 参数 flag 是要写入的布尔值。
func boolInt(flag bool) int {
	if flag {
		return 1
	}
	return 0
}
