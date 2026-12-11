// Package database 打开应用的 SQLite 数据库，并负责表结构初始化。
//
// 每个 feature 自己声明表结构（schema.go）并实现 Migrator 接口，启动时
// 由这里按顺序执行；数据库本身不认识任何业务表。
//
// 0.7.0 起数据结构与表结构重新设计，不兼容 0.6.x 的数据库：打开时如果发现
// 文件是旧版本（没有本应用的 application_id）或来自更高版本，就把它改名为
// flowlog-legacy-<时间戳>.db 保留下来，再新建一个空库——旧数据不迁移，但也
// 不会被覆盖删除。
package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// FileName 是数据库文件名。
const FileName = "flowlog.db"

// ApplicationID 是本应用数据库文件的标识，写在 SQLite 的 application_id 头字段里。
//
// 取 "FLOG" 的 ASCII 值：旧版本没有写这个字段（值为 0），据此区分新库与旧库。
const ApplicationID = 0x464C4F47

// SchemaVersion 是当前表结构版本，记在 PRAGMA user_version 里。
const SchemaVersion = 1

// Migrator 是一个 feature 的表结构初始化器。
type Migrator interface {
	// Name 是 feature 名，用于错误信息与迁移日志。
	Name() string
	// Migrate 在事务里创建该 feature 的表与索引；必须可以重复执行。
	Migrate(ctx context.Context, tx *sqlite.Tx) error
}

// DB 是打开的数据库。
type DB struct {
	*sqlite.DB
	// path 是数据库文件路径。
	path string
}

// Path 返回数据库文件的绝对路径。
func (d *DB) Path() string {
	return d.path
}

// Size 返回数据库文件当前的字节数，用于设置页展示。
func (d *DB) Size() int64 {
	info, err := os.Stat(d.path)
	if err != nil {
		return 0
	}
	return info.Size()
}

// Open 打开（必要时创建）数据库，执行各 feature 的表结构初始化。
//
// 参数 path 是数据库文件路径；migrators 是各 feature 的初始化器，按顺序执行。
// 第二个返回值是旧库被改名保存后的路径，没有旧库时为空字符串。
func Open(path string, migrators []Migrator) (*DB, string, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, "", fmt.Errorf("创建数据目录: %w", err)
	}

	// 旧库或坏文件：先改名保留，再新建。
	quarantined, err := quarantineIfForeign(path)
	if err != nil {
		return nil, "", err
	}

	db, err := sqlite.Open(context.Background(), path, sqlite.OpenOptions{})
	if err != nil {
		return nil, quarantined, fmt.Errorf("打开数据库 %s: %w", path, err)
	}
	wrapper := &DB{DB: db, path: path}

	// WAL 让读写并发更稳；失败不致命，回落到默认的 rollback journal。
	if _, err := db.Query(context.Background(), `PRAGMA journal_mode = WAL`); err != nil {
		log.Printf("database: 打开 WAL 失败，使用默认日志模式: %v", err)
	}

	if err := migrate(wrapper, migrators); err != nil {
		db.Close()
		return nil, quarantined, err
	}
	return wrapper, quarantined, nil
}

// isOwnDatabase 报告文件是否已经是本版本（或将来版本）的数据库。
//
// 判定标准：application_id 等于 ApplicationID，且 user_version 不高过当前版本。
// 返回 userVersion 供错误信息使用。
func isOwnDatabase(path string) (own bool, userVersion int, err error) {
	db, openErr := sqlite.Open(context.Background(), path, sqlite.OpenOptions{ReadOnly: true})
	if openErr != nil {
		// 不是 SQLite 文件或文件损坏：当作外来文件处理。
		return false, 0, nil
	}
	defer db.Close()

	ctx := context.Background()
	appID, err := pragmaInt(ctx, db, "application_id")
	if err != nil {
		return false, 0, fmt.Errorf("读取 application_id: %w", err)
	}
	version, err := pragmaInt(ctx, db, "user_version")
	if err != nil {
		return false, 0, fmt.Errorf("读取 user_version: %w", err)
	}
	if appID != ApplicationID {
		return false, version, nil
	}
	if version > SchemaVersion {
		return false, version, nil
	}
	return true, version, nil
}

// quarantineIfForeign 在文件存在且不是本版本数据库时，把它改名保留。
//
// 返回旧库改名后的路径；文件不存在或已是本版本数据库时返回空字符串。
func quarantineIfForeign(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("检查数据库文件: %w", err)
	}
	if info.Size() == 0 {
		return "", nil
	}

	own, version, err := isOwnDatabase(path)
	if err != nil {
		return "", err
	}
	if own {
		return "", nil
	}

	stamp := time.Now().Format("20060102-150405")
	legacy := filepath.Join(filepath.Dir(path), "flowlog-legacy-"+stamp+".db")
	if err := os.Rename(path, legacy); err != nil {
		return "", fmt.Errorf("保留旧数据库为 %s: %w", legacy, err)
	}
	// WAL 模式下的伴生文件跟着改名，避免旧库看起来损坏。
	for _, suffix := range []string{"-wal", "-shm"} {
		_ = os.Rename(path+suffix, legacy+suffix)
	}
	log.Printf("database: 发现旧版或更高版本的数据库（user_version=%d），已保留为 %s，并新建空库", version, legacy)
	return legacy, nil
}

// migrate 执行各 feature 的表结构初始化，再写入版本标记。
func migrate(db *DB, migrators []Migrator) error {
	ctx := context.Background()
	err := db.TransactionFunc(ctx, func(tx *sqlite.Tx) error {
		for _, migrator := range migrators {
			if err := migrator.Migrate(ctx, tx); err != nil {
				return fmt.Errorf("%s 表结构: %w", migrator.Name(), err)
			}
		}
		// PRAGMA 不接受参数绑定，这里的值都是编译期常量，不涉及外部输入。
		if _, err := tx.Execute(fmt.Sprintf(`PRAGMA application_id = %d`, ApplicationID)); err != nil {
			return fmt.Errorf("写入 application_id: %w", err)
		}
		if _, err := tx.Execute(fmt.Sprintf(`PRAGMA user_version = %d`, SchemaVersion)); err != nil {
			return fmt.Errorf("写入 user_version: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("初始化数据库: %w", err)
	}
	return nil
}

// pragmaInt 读取一个返回单个整数的 PRAGMA。
func pragmaInt(ctx context.Context, db *sqlite.DB, name string) (int, error) {
	rows, err := db.Query(ctx, "PRAGMA "+name)
	if err != nil {
		return 0, err
	}
	if len(rows.Values) == 0 || len(rows.Values[0]) == 0 {
		return 0, nil
	}
	switch value := rows.Values[0][0].(type) {
	case int64:
		return int(value), nil
	case float64:
		return int(value), nil
	}
	return 0, nil
}
