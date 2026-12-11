package studylog

import (
	"context"

	"flowlog-desktop/internal/shared/lang/locales"
)

// Reload 重新从数据库读取全部学记，并在恢复备份之后刷新界面状态。
//
// 恢复备份会整体替换数据库里的内容；服务需要在主线程重新读一遍，页面才会
// 显示新数据。读库失败时保持原状态并提示用户。
func (s *Service) Reload() {
	entries, err := s.repo.All(context.Background())
	if err != nil {
		s.feedback.Error(locales.StudyReadFailed(), err.Error())
		return
	}
	s.days.Set(groupDays(entries, s.clock.Today.Peek()))
}
