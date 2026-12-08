package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/features/studylog"
	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/shared/utils"
)

// BackupFormat 是备份文件的格式版本。
//
//	1  v0.3：待办放在 Day 里
//	2  v0.4：待办独立，带截止日期
//	3  v0.6：加入随笔
const BackupFormat = 3

// Backup 是导出的备份文件内容：一个 JSON 文件带走全部数据。
type Backup struct {
	App        string            `json:"app"`
	Format     int               `json:"format"`
	ExportedAt time.Time         `json:"exportedAt"`
	Version    string            `json:"version,omitempty"`
	Settings   settings.Settings `json:"settings"`
	Days       []studylog.Day    `json:"days"`
	Todos      []todo.Todo       `json:"todos"`
	Notes      []journal.Note    `json:"notes"`
}

// Export 把全部数据写成一份 JSON 备份。
func (s *Store) Export(w io.Writer) error {
	days, err := s.Days()
	if err != nil {
		return err
	}
	todos, err := s.Todos()
	if err != nil {
		return err
	}
	notes, err := s.Notes()
	if err != nil {
		return err
	}
	st, err := s.Settings()
	if err != nil {
		return err
	}
	b := Backup{
		App:        "FlowLog",
		Format:     BackupFormat,
		ExportedAt: time.Now(),
		Settings:   st,
		Days:       days,
		Todos:      todos,
		Notes:      notes,
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(b); err != nil {
		return fmt.Errorf("写备份: %w", err)
	}
	return nil
}

// ExportFile 把备份写到 path。
//
// 先写同目录下的临时文件，成功后再改名：写到一半崩溃也不会留下一个
// 看起来正常、其实截断了的备份文件。
func (s *Store) ExportFile(path string) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("创建备份文件: %w", err)
	}
	if err := s.Export(f); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("写备份: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("写备份: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("重命名备份: %w", err)
	}
	return nil
}

// ReadBackup 解析并校验一份备份文件。
func ReadBackup(path string) (*Backup, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取备份: %w", err)
	}
	var b Backup
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, ErrNotBackup
	}
	if b.App != "FlowLog" || b.Format < 1 {
		return nil, ErrNotBackup
	}
	for i := range b.Days {
		if err := validDate(b.Days[i].Date); err != nil {
			return nil, fmt.Errorf("备份里有一天的日期不合法: %w", err)
		}
		b.Days[i].Normalize()
	}
	for i := range b.Todos {
		if b.Todos[i].Due != "" {
			if err := validDate(b.Todos[i].Due); err != nil {
				return nil, fmt.Errorf("备份里有一条待办的截止日期不合法: %w", err)
			}
		}
		if b.Todos[i].ID == "" {
			b.Todos[i].ID = utils.NewID()
		}
	}
	for i := range b.Notes {
		if err := validDate(b.Notes[i].Date); err != nil {
			return nil, fmt.Errorf("备份里有一条随笔的日期不合法: %w", err)
		}
		if b.Notes[i].ID == "" {
			b.Notes[i].ID = utils.NewID()
		}
	}
	b.Settings.Theme = settings.NormalizeTheme(b.Settings.Theme)
	return &b, nil
}

// Restore 用备份替换当前全部数据。
func (s *Store) Restore(b *Backup) error {
	if b == nil {
		return ErrNotBackup
	}
	if err := s.DeleteAll(); err != nil {
		return err
	}
	for _, day := range b.Days {
		if err := s.SaveDay(day); err != nil {
			return err
		}
	}
	for _, todo := range b.Todos {
		if err := s.SaveTodo(todo); err != nil {
			return err
		}
	}
	for _, note := range b.Notes {
		if err := s.SaveNote(note); err != nil {
			return err
		}
	}
	return s.SaveSettings(b.Settings)
}

// IsNotBackup 报告错误是不是「文件不是备份」。
func IsNotBackup(err error) bool { return errors.Is(err, ErrNotBackup) }
