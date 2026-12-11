package todo

import (
	"context"

	"flowlog-desktop/internal/shared/lang/locales"
)

// Reload 重新从数据库读取全部待办，并在恢复备份之后刷新界面状态。
//
// 读库失败时保持原状态并提示用户。
func (s *Service) Reload() {
	items, err := s.repo.All(context.Background())
	if err != nil {
		s.fb.Error(locales.TodoReadFailed(), err.Error())
		return
	}
	Sort(items)
	s.todos.Set(items)
}
