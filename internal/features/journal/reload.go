package journal

import (
	"context"

	"flowlog-desktop/internal/shared/lang/locales"
)

// Reload 重新从数据库读取全部随笔，并在恢复备份之后刷新界面状态。
//
// 读库失败时保持原状态并提示用户。
func (s *Service) Reload() {
	entries, err := s.repo.All(context.Background())
	if err != nil {
		s.feedback.Error(locales.JournalReadFailed(), err.Error())
		return
	}
	SortEntries(entries)
	s.entries.Set(entries)
}
