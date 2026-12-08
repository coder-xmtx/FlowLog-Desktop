package settings

// Settings 是应用级设置。
type Settings struct {
	// Theme 是 "dark"、"light" 或 "system"。
	Theme string `json:"theme"`
	// UserName 是用户在首次启动时留下的称呼。
	UserName string `json:"userName,omitempty"`
	// Onboarded 记录首次启动引导是否已经完成。
	Onboarded bool `json:"onboarded,omitempty"`
	// AutoBackup 表示是否每天自动备份一次数据。
	AutoBackup bool `json:"autoBackup"`
	// BackupKeep 是自动备份保留的份数（BackupKeepMin–BackupKeepMax）。
	BackupKeep int `json:"backupKeep"`
	// Language 是界面语言：zh-Hans（默认）或 en。
	Language string `json:"language,omitempty"`
}

// 外观取值。新装默认深色。
const (
	ThemeDark   = "dark"
	ThemeLight  = "light"
	ThemeSystem = "system"
)

// NormalizeTheme 把未知的外观值收敛成默认值（深色）。
func NormalizeTheme(theme string) string {
	switch theme {
	case ThemeLight, ThemeSystem, ThemeDark:
		return theme
	default:
		return ThemeDark
	}
}

// DefaultSettings 返回新装应用的默认设置。
//
// 默认深色外观；自动备份默认打开，保留最近 14 份——数据无价，
// 备份的代价只是几 KB 磁盘。
func DefaultSettings() Settings {
	return Settings{
		Theme:      ThemeDark,
		AutoBackup: true,
		BackupKeep: DefaultBackupKeep,
	}
}

// 自动备份保留份数的取值范围与默认值。
const (
	BackupKeepMin     = 3
	BackupKeepMax     = 60
	DefaultBackupKeep = 14
)

// NormalizeSettings 把设置里越界的字段收敛到合法范围。
//
// 读数据库、读备份、保存之前都调用它，避免 0 份或负数份备份这种状态。
func NormalizeSettings(st Settings) Settings {
	st.Theme = NormalizeTheme(st.Theme)
	st.BackupKeep = NormalizeBackupKeep(st.BackupKeep)
	return st
}

// NormalizeBackupKeep 把保留份数收敛到 [BackupKeepMin, BackupKeepMax]。
func NormalizeBackupKeep(n int) int {
	if n <= 0 {
		return DefaultBackupKeep
	}
	if n < BackupKeepMin {
		return BackupKeepMin
	}
	if n > BackupKeepMax {
		return BackupKeepMax
	}
	return n
}
