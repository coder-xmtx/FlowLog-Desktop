// Package settings 是应用级设置的 feature：实体、持久化接口、表结构与业务服务。
//
// 设置只有一行：外观、界面语言、用户称呼、首次启动引导状态与自动备份策略。
// 0.7.0 起表结构由 schema.go 初始化，读写都经过 repository.go 定义的接口，
// 界面只接触 service.go 公开的信号与方法。
package settings

import "strings"

// Theme 是界面外观，取 ThemeDark、ThemeLight、ThemeSystem 之一。
type Theme string

// 界面外观取值；新装默认深色。
const (
	// ThemeDark 是深色外观，新装默认。
	ThemeDark Theme = "dark"
	// ThemeLight 是浅色外观。
	ThemeLight Theme = "light"
	// ThemeSystem 跟随系统的深浅色设置。
	ThemeSystem Theme = "system"
)

// Valid 报告主题是否属于三个合法取值之一。
func (theme Theme) Valid() bool {
	switch theme {
	case ThemeDark, ThemeLight, ThemeSystem:
		return true
	default:
		return false
	}
}

// ParseTheme 把外部字符串解析成主题；无法识别时回落到 ThemeDark。
//
// 参数 value 是数据库或备份里的主题字符串，空字符串按无法识别处理。
func ParseTheme(value string) Theme {
	theme := Theme(value)
	if theme.Valid() {
		return theme
	}
	return ThemeDark
}

// Language 是界面语言，取 LanguageChinese、LanguageEnglish 之一。
type Language string

// 界面语言取值；简体中文是源语言，也是默认语言。
const (
	// LanguageChinese 是简体中文，新装默认。
	LanguageChinese Language = "zh-Hans"
	// LanguageEnglish 是英文。
	LanguageEnglish Language = "en"
)

// Valid 报告语言是否是支持的两个取值之一。
func (language Language) Valid() bool {
	switch language {
	case LanguageChinese, LanguageEnglish:
		return true
	default:
		return false
	}
}

// ParseLanguage 把外部字符串解析成界面语言；无法识别时回落到简体中文。
//
// 参数 value 是数据库或备份里的语言字符串；除精确的 "en" 外，也接受
// "en-US"、"en_GB" 这类英文变体，避免系统语言直接写进数据时丢掉英文。
func ParseLanguage(value string) Language {
	switch {
	case value == string(LanguageEnglish),
		strings.HasPrefix(value, "en-"),
		strings.HasPrefix(value, "en_"):
		return LanguageEnglish
	default:
		return LanguageChinese
	}
}

// 自动备份保留份数的取值范围与默认值。
const (
	// BackupKeepMin 是自动备份最少保留的份数。
	BackupKeepMin = 3
	// BackupKeepMax 是自动备份最多保留的份数。
	BackupKeepMax = 60
	// DefaultBackupKeep 是新装应用默认保留的备份份数。
	DefaultBackupKeep = 14
)

// Settings 是应用级设置，对应数据库里唯一的一行。
type Settings struct {
	// DisplayName 是用户称呼，首页问候会用到；空字符串表示还没设置。
	DisplayName string
	// Theme 是界面外观：深色、浅色或跟随系统。
	Theme Theme
	// Language 是界面语言：简体中文或英文。
	Language Language
	// OnboardingDone 表示首次启动的称呼引导已经完成或跳过。
	OnboardingDone bool
	// AutoBackup 表示是否每天自动备份一次数据。
	AutoBackup bool
	// BackupKeep 是自动备份保留的份数，合法范围 3..60，默认 14。
	BackupKeep int
}

// Default 返回新装应用的默认设置。
//
// 默认深色外观、简体中文、引导未完成；自动备份默认打开并保留 14 份——
// 数据无价，而备份只占几 KB 磁盘。
func Default() Settings {
	return Settings{
		Theme:      ThemeDark,
		Language:   LanguageChinese,
		AutoBackup: true,
		BackupKeep: DefaultBackupKeep,
	}
}

// Normalize 把设置里越界或无法识别的字段收敛到合法状态。
//
// 无法识别的主题回落到深色，无法识别的语言回落到简体中文；
// BackupKeep 为 0 或负数时回落到默认的 14，其余夹在 3..60 之间。
// 读数据库、读备份与写数据库之前都调用它，避免出现 0 份备份这类状态。
//
// 参数 value 是待收敛的设置；返回收敛后的新值，不修改入参。
func Normalize(value Settings) Settings {
	value.Theme = ParseTheme(string(value.Theme))
	value.Language = ParseLanguage(string(value.Language))
	value.BackupKeep = NormalizeBackupKeep(value.BackupKeep)
	return value
}

// NormalizeBackupKeep 把自动备份保留份数收敛到 [BackupKeepMin, BackupKeepMax]。
//
// 参数 keep 是原始份数；0 或负数表示从未设置过，返回 DefaultBackupKeep。
func NormalizeBackupKeep(keep int) int {
	switch {
	case keep <= 0:
		return DefaultBackupKeep
	case keep < BackupKeepMin:
		return BackupKeepMin
	case keep > BackupKeepMax:
		return BackupKeepMax
	default:
		return keep
	}
}
