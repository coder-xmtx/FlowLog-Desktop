package settings

import (
	"context"

	"flowlog-desktop/internal/shared/lang/locales"
)

// Reload 重新从数据库读取设置，并在恢复备份之后刷新界面状态。
//
// 读库失败时保持原状态并提示用户。
func (s *Service) Reload() {
	value, err := s.repository.Load(context.Background())
	if err != nil {
		s.feedback.Error(locales.ErrorReadSettingsFailed(), err.Error())
		return
	}
	s.current.Set(Normalize(value))
}
