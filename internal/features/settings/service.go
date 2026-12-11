package settings

import (
	"context"
	"fmt"
	"strings"

	"flowlog-desktop/internal/shared/feedback"
	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo/ui"
)

// Service 是设置功能对界面暴露的接口：持有当前设置，读写都经过 Repository，
// 界面只绑定 Settings 信号并调用下面的方法。
type Service struct {
	// repository 是设置的持久化仓库。
	repository Repository
	// feedback 是全局提示中心：写库失败时提示用户。
	feedback *feedback.Center
	// current 是当前设置，界面绑定它并跟随变化。
	current *ui.Signal[Settings]
}

// New 创建设置服务，并在构造时同步读出设置。
//
// 参数 repository 是设置仓库；feedbackCenter 是全局反馈中心，写库失败时提示用户。
// 读库失败时返回错误：设置是应用启动的前置条件，调用方应中止启动并处理错误。
// 读到的值会先经过 Normalize，之后各方法都基于归一化后的值工作。
func New(repository Repository, feedbackCenter *feedback.Center) (*Service, error) {
	loaded, err := repository.Load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("读取设置: %w", err)
	}
	return &Service{
		repository: repository,
		feedback:   feedbackCenter,
		current:    ui.NewSignal(Normalize(loaded)),
	}, nil
}

// Settings 返回当前设置的信号；界面读它并跟随变化。
func (service *Service) Settings() *ui.Signal[Settings] {
	return service.current
}

// SetTheme 切换界面外观并写库。
//
// 参数 theme 是新的外观；写库失败时提示用户，内存里的设置保持原值。
func (service *Service) SetTheme(theme Theme) {
	_ = service.update(func(current Settings) Settings {
		current.Theme = theme
		return current
	})
}

// SetLanguage 切换界面语言并写库。
//
// 参数 language 是新的语言；写库失败时提示用户，内存里的设置保持原值。
// 界面语言的实际应用（切换文案）由调用方监听 Settings 信号后完成。
func (service *Service) SetLanguage(language Language) {
	_ = service.update(func(current Settings) Settings {
		current.Language = language
		return current
	})
}

// SetDisplayName 修改用户称呼并写库。
//
// 参数 name 是新的称呼，写入前去掉首尾空白。返回写库错误，便于界面在失败时
// 保持输入框打开；失败时同时通过 feedback 提示用户，内存里的设置保持原值。
func (service *Service) SetDisplayName(name string) error {
	trimmed := strings.TrimSpace(name)
	return service.update(func(current Settings) Settings {
		current.DisplayName = trimmed
		return current
	})
}

// SetAutoBackup 打开或关闭每日自动备份并写库。
//
// 参数 enabled 为 true 表示打开自动备份；写库失败时提示用户并保持内存原值。
func (service *Service) SetAutoBackup(enabled bool) {
	_ = service.update(func(current Settings) Settings {
		current.AutoBackup = enabled
		return current
	})
}

// SetBackupKeep 设置自动备份保留份数并写库。
//
// 参数 keep 是新的份数，会被 Normalize 夹到 3..60；写库失败时提示用户并保持内存原值。
func (service *Service) SetBackupKeep(keep int) {
	_ = service.update(func(current Settings) Settings {
		current.BackupKeep = keep
		return current
	})
}

// FinishOnboarding 保存用户称呼，并把首次启动引导标记为完成。
//
// 参数 displayName 是用户输入的称呼，写入前去掉首尾空白；称呼是否为空应由
// 界面在调用前校验（服务层不做校验，空称呼按跳过处理）。
//
// 引导状态只在这里和 SkipOnboarding 里改，原因记在 Service 的说明里：
// 旧版把「已完成」写进一个 ui.Watch 回调，而 ui.Watch 创建时会立刻用当前值
// 执行一次——那时引导弹窗还没打开，状态被误判为「已关闭」，于是首次启动就被
// 记成已完成，弹窗永远不出现。新实现只在用户明确点击「开始使用」或「以后再说」
// 时写库，启动流程只读状态、不改状态。
//
// 写库失败时提示用户并保持内存原值，引导保持未完成，界面可以在下次启动再问。
func (service *Service) FinishOnboarding(displayName string) {
	trimmed := strings.TrimSpace(displayName)
	_ = service.update(func(current Settings) Settings {
		current.DisplayName = trimmed
		current.OnboardingDone = true
		return current
	})
}

// SkipOnboarding 跳过首次启动引导：不写称呼，只记住已经问过。
//
// 写库失败时提示用户并保持内存原值；引导状态只在用户明确跳过时改变。
func (service *Service) SkipOnboarding() {
	_ = service.update(func(current Settings) Settings {
		current.OnboardingDone = true
		return current
	})
}

// update 修改并保存设置：先写库，成功后更新内存信号；失败时内存保持原值。
//
// 参数 mutate 接收当前设置、返回改好的设置，结果会先经过 Normalize。
// 返回写库错误；失败时通过 feedback 提示用户，并保持 Settings 信号不变。
func (service *Service) update(mutate func(Settings) Settings) error {
	previous := service.current.Peek()
	next := Normalize(mutate(previous))
	if next == previous {
		return nil
	}
	if err := service.repository.Save(context.Background(), next); err != nil {
		service.feedback.Error(locales.ErrorSaveSettingsFailed(), err.Error())
		return err
	}
	service.current.Set(next)
	return nil
}
