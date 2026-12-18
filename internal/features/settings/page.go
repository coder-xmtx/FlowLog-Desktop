// Package settings 是设置功能：偏好设置的存取，以及设置页本身。
//
// 设置页需要一些超出本 feature 的能力（缓存目录、备份、检查更新），这些通过
// Env 接口由 app 层注入；settings 包不 import app，保持依赖方向单向。
package settings

import (
	"strings"

	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 应用自述信息，关于页展示。
const (
	// AppAuthor 是作者名。
	AppAuthor = "Mixsu"
	// RepoURL 是仓库地址。
	RepoURL = "https://github.com/coder-xmtx/FlowLog-Desktop"
	// LicenseName 是开源许可证。
	LicenseName = "MIT"
	// UpdateHost 是更新来源名称。
	UpdateHost = "GitHub Releases"
)

// Env 是设置页需要的应用环境，由 app 层实现。
type Env interface {
	// AppVersion 返回应用版本号（不带 v 前缀）。
	AppVersion() string
	// DataDir 返回数据库与备份所在的目录。
	DataDir() string
	// DocumentsDir 返回默认文稿目录。
	DocumentsDir() string
	// CacheDir 返回缓存根目录。
	CacheDir() string
	// WallpaperCacheDir 返回每日一图缓存目录。
	WallpaperCacheDir() string
	// BackupsDir 返回自动备份目录。
	BackupsDir() string
	// OpenPath 用系统文件管理器打开目录。
	OpenPath(path string)
	// DataSummary 返回记录天数、记录条数与待办条数，用于数据卡片的摘要。
	DataSummary() (days, entries, todos int)
	// DatabaseSize 返回数据库文件大小（字节）。
	DatabaseSize() int64

	// BackupSeq 在每次备份后加一，备份状态文字跟着它重算。
	BackupSeq() *ui.Signal[int]
	// BackupStatus 返回“上次备份 …”的一行说明。
	BackupStatus() string
	// BackupNow 立即备份一次。
	BackupNow()
	// ExportBackup 导出备份到用户选择的位置。
	ExportBackup()
	// RestoreBackup 让用户选择备份文件并恢复。
	RestoreBackup()

	// UpdateSupported 报告这个构建是否支持自动更新。
	UpdateSupported() bool
	// UpdateChecking 报告是否正在检查更新。
	UpdateChecking() *ui.Signal[bool]
	// UpdateInstalling 报告是否正在下载安装更新。
	UpdateInstalling() *ui.Signal[bool]
	// UpdateProgress 是安装进度，0–1。
	UpdateProgress() *ui.Signal[float64]
	// UpdateError 是最近一次检查或安装的错误。
	UpdateError() *ui.Signal[string]
	// UpdateVersion 是发现的新版本号；空表示没有新版本。
	UpdateVersion() *ui.Signal[string]
	// UpdateNotes 是新版本的更新说明。
	UpdateNotes() *ui.Signal[string]
	// CheckUpdates 检查更新；manual 为真时把结果反馈到界面。
	CheckUpdates(manual bool)
	// InstallUpdate 下载并安装待安装的更新。
	InstallUpdate()
	// ReleaseNotes 是当前版本的发布说明。
	ReleaseNotes() *ui.Signal[string]
}

// Page 是设置模式的整页内容：外观、账户、数据、缓存位置、快捷键与关于。
//
// 参数 service 是设置服务，env 是应用环境（路径、备份、更新）。
func Page(service *Service, env Env) ui.Element {
	window := ui.Current().Size()
	// 宽窗口用两列排布，避免设置卡片孤零零地缩在中间、左右大片留白；
	// 窗口变窄时退回单列，保证内容不被压扁。
	stacked := func() bool { return window.Get().Width < 1080 }

	return ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill), s.MaxWidth(design.PageMaxWidth),
					s.Padding(26, 32, 40),
				).Children(func() {
					ui.Show(stacked, func() {
						ui.Column().Style(s.Gap(16)).Children(func() {
							appearanceSection(service)
							accountSection(service)
							dataSection(service, env)
							cacheSection(env)
							shortcutsSection()
							aboutSection(env)
						})
					}, func() {
						ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(16)).Children(func() {
								appearanceSection(service)
								accountSection(service)
								dataSection(service, env)
							})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(16)).Children(func() {
								cacheSection(env)
								shortcutsSection()
								aboutSection(env)
							})
						})
					})
				})
			})
		})
	})
}

// appearanceSection 是“外观”卡片：明暗模式与界面语言。
//
// 参数 service 是设置服务。
func appearanceSection(service *Service) {
	components.SectionCard(locales.SettingsAppearance(), locales.SettingsAppearanceDescription(), func() {
		themeChoice := ui.NewSignal(themeIndex(service.Settings().Peek().Theme))
		ui.Watch(func() Theme { return service.Settings().Get().Theme }, func(value Theme, _ Theme) {
			if index := themeIndex(value); themeChoice.Peek() != index {
				themeChoice.Set(index)
			}
		})
		ui.Watch(themeChoice.Get, func(index int, _ int) {
			if theme := themeAt(index); theme != service.Settings().Peek().Theme {
				service.SetTheme(theme)
			}
		})
		components.IconSegmentedButton("settings-theme", themeChoice, 470,
			components.SegmentOption{Icon: icon.Moon, Label: locales.SettingsThemeDark()},
			components.SegmentOption{Icon: icon.Sun, Label: locales.SettingsThemeLight()},
			components.SegmentOption{Icon: icon.Monitor, Label: locales.SettingsThemeSystem()},
		)
		components.Subtitle(locales.SettingsThemeDescription())

		components.Divider()

		languageIndex := 0
		if service.Settings().Peek().Language == LanguageEnglish {
			languageIndex = 1
		}
		languageChoice := ui.NewSignal(languageIndex)
		ui.Watch(func() Language { return service.Settings().Get().Language }, func(value Language, _ Language) {
			index := 0
			if value == LanguageEnglish {
				index = 1
			}
			if languageChoice.Peek() != index {
				languageChoice.Set(index)
			}
		})
		ui.Watch(languageChoice.Get, func(index int, _ int) {
			value := LanguageChinese
			if index == 1 {
				value = LanguageEnglish
			}
			if service.Settings().Peek().Language != value {
				service.SetLanguage(value)
			}
		})
		components.IconSegmentedButton("settings-language", languageChoice, 470,
			components.SegmentOption{Icon: icon.Globe, Label: locales.SettingsLanguageChinese()},
			components.SegmentOption{Icon: icon.LetterA, Label: locales.SettingsLanguageEnglish()},
		)
		components.Subtitle(locales.SettingsLanguageHint())
	})
}

// themeIndex 把主题换成外观分段控件的下标。
//
// 参数 theme 是当前主题。
func themeIndex(theme Theme) int {
	switch theme {
	case ThemeLight:
		return 1
	case ThemeSystem:
		return 2
	}
	return 0
}

// themeAt 把外观分段控件的下标换回主题。
//
// 参数 index 是分段控件里的位置。
func themeAt(index int) Theme {
	switch index {
	case 1:
		return ThemeLight
	case 2:
		return ThemeSystem
	}
	return ThemeDark
}

// accountSection 是“账户”卡片：首页问候用的称呼。
//
// 参数 service 是设置服务。
func accountSection(service *Service) {
	displayName := ui.NewSignal(service.Settings().Peek().DisplayName)
	ui.Watch(func() string { return service.Settings().Get().DisplayName }, func(value string, _ string) {
		if displayName.Peek() != value {
			displayName.Set(value)
		}
	})

	save := func() {
		if err := service.SetDisplayName(displayName.Peek()); err != nil {
			return
		}
	}
	components.SectionCard(locales.SettingsAccount(), "", func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			input := ui.TextInput(displayName).
				MaxLength(24).
				Placeholder(locales.SettingsDisplayNamePlaceholder())
			input.OnSubmit(save)
			input.Label(locales.SettingsDisplayName()).
				Key("settings-name").
				Style(s.Height(design.ControlHeight), s.Grow(1))
			components.FilledButton("settings-save-name", locales.CommonSave(), nil, save)
		})
		components.Subtitle(locales.SettingsDisplayNameDescription())
	})
}

// dataSection 是“数据”卡片：数据库信息、备份与自动备份。
//
// 参数 service 是设置服务，env 提供备份与统计能力。
func dataSection(service *Service, env Env) {
	components.SectionCard(locales.SettingsData(), locales.SettingsDataDescription(), func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				days, entries, todos := env.DataSummary()
				return locales.SettingsDataSummary(days, entries, todos)
			}).Style(s.FontSize(design.FontBody), s.TextColor(design.PaletteOf().OnSurface))
			ui.Spacer()
			ui.Text(func() string { return utils.FormatSize(env.DatabaseSize()) }).Style(
				s.FontSize(design.FontCaption), s.TextColor(design.PaletteOf().OnSurfaceVariant),
			)
		})

		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			components.OutlinedButton("settings-export-backup", locales.SettingsBackupSend(), icon.Download, env.ExportBackup)
			components.OutlinedButton("settings-restore-backup", locales.SettingsBackupRestore(), icon.Upload, env.RestoreBackup)
		})
		components.Subtitle(locales.SettingsBackupDescription())

		components.Divider()
		autoBackupRow(service, env)
	})
}

// autoBackupRow 是自动备份那一行：开关、保留份数、最近备份与手动备份。
//
// 参数 service 是设置服务，env 提供备份状态与手动备份。
func autoBackupRow(service *Service, env Env) {
	palette := design.PaletteOf()

	auto := ui.NewSignal(service.Settings().Peek().AutoBackup)
	keep := ui.NewSignal(float64(service.Settings().Peek().BackupKeep))
	ui.Watch(func() Settings { return service.Settings().Get() }, func(value Settings, _ Settings) {
		if auto.Peek() != value.AutoBackup {
			auto.Set(value.AutoBackup)
		}
		if keep.Peek() != float64(value.BackupKeep) {
			keep.Set(float64(value.BackupKeep))
		}
	})
	ui.Watch(auto.Get, func(enabled bool, _ bool) {
		if service.Settings().Peek().AutoBackup != enabled {
			service.SetAutoBackup(enabled)
		}
	})
	ui.Watch(keep.Get, func(value float64, _ float64) {
		if service.Settings().Peek().BackupKeep != int(value) {
			service.SetBackupKeep(int(value))
		}
	})

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(locales.SettingsBackupAuto()).Style(
			s.FontSize(design.FontBody), s.FontWeight(600), s.TextColor(palette.OnSurface),
		)
		ui.Switch(auto, "").Key("settings-auto-backup").
			Label(locales.SettingsBackupAutoHint()).
			Tooltip(locales.SettingsBackupAutoHint())
		ui.Spacer()
		ui.Text(locales.SettingsBackupKeep()).Style(
			s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
		)
		components.NumberStepper(keep, BackupKeepMin, BackupKeepMax, 1, locales.SettingsBackupKeep())
		ui.Text(locales.SettingsBackupCopiesUnit()).Style(
			s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
		)
	})
	components.Subtitle(locales.SettingsBackupAutoHint())

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(func() string {
			env.BackupSeq().Get()
			return env.BackupStatus()
		}).Style(
			s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
			s.SingleLine(true), s.Grow(1),
		).Tooltip(env.BackupsDir())
		components.TextButton("settings-backup-now", locales.SettingsBackupNow(), env.BackupNow)
	})
}

// cacheSection 是“缓存位置”卡片：应用的每个目录都写出来，并能直接打开。
//
// 参数 env 提供各目录路径与打开动作。
func cacheSection(env Env) {
	palette := design.PaletteOf()

	components.SectionCard(locales.SettingsCache(), locales.SettingsCacheDescription(), func() {
		cacheRow("data", locales.SettingsCacheData(), env.DataDir(), env)
		cacheRow("documents", locales.SettingsCacheDocuments(), env.DocumentsDir(), env)
		cacheRow("wallpaper", locales.SettingsCacheWallpaper(), env.WallpaperCacheDir(), env)
		cacheRow("backups", locales.SettingsBackupAuto(), env.BackupsDir(), env)
		ui.Text(locales.SettingsCacheWarning()).Style(
			s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
			s.LineHeight(1.5),
		)
	})
}

// cacheRow 是缓存位置里的一行：目录名、完整路径与“打开”按钮。
//
// 参数 key 是稳定身份（不随界面语言变化），label 是目录名，
// path 是完整路径，env 提供打开动作。
func cacheRow(key, label, path string, env Env) {
	palette := design.PaletteOf()
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(
			s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
			s.Width(96), s.NoShrink(true), s.LineHeight(1.4),
		)
		ui.Box().Style(
			s.Grow(1), s.Padding(7, 10), s.Radius(design.RadiusXS),
			s.Background(design.InsetSurface()),
		).Children(func() {
			// 路径通常较长且没有空格：允许任意位置换行，最多两行，避免被截断。
			ui.Text(path).Style(
				s.FontSize(design.FontTiny), s.Font("monospace"),
				s.BreakAll(true), s.MaxLines(2), s.LineHeight(1.4),
				s.TextColor(palette.OnSurfaceVariant),
			).Tooltip(path).Selectable()
		})
		components.IconButton("settings-open-cache-"+key, locales.SettingsCacheOpen(), icon.FolderOpen, func() {
			env.OpenPath(path)
		})
	})
}

// shortcutsSection 是快捷键列表。
func shortcutsSection() {
	keys := []struct {
		// Keys 是快捷键写法。
		Keys string
		// What 是这个快捷键做什么。
		What string
	}{
		{platform.CmdName() + " + 1 / 2 / 3", locales.SettingsShortcutModes()},
		{platform.CmdName() + " + N", locales.SettingsShortcutNewRecord()},
		{platform.CmdName() + " + F", locales.SettingsShortcutSearch()},
		{platform.CmdName() + " + S", locales.SettingsShortcutSave()},
		{platform.CmdName() + " + Enter", locales.CommonSave()},
		{"Esc", locales.SettingsShortcutCloseDialog()},
	}
	components.SectionCard(locales.SettingsShortcuts(), "", func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			for _, item := range keys {
				key := item.Keys
				components.KVRow(key, func() {
					ui.Text(item.What).Style(
						s.FontSize(design.FontCaption), s.TextColor(design.PaletteOf().OnSurfaceVariant),
					)
				})
			}
		})
	})
}

// aboutSection 是“关于”卡片：应用信息、版本与更新。
//
// 参数 env 提供版本、更新状态与发布说明。
func aboutSection(env Env) {
	palette := design.PaletteOf()

	components.SectionCard(locales.SettingsAbout(), "", func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			if bitmap := components.AppIcon(); bitmap != nil {
				ui.Image(bitmap).Style(s.Width(56), s.Height(56), s.NoShrink(true))
			}
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Baseline)).Children(func() {
					ui.Text(locales.AppName()).Style(
						s.FontSize(design.FontHero), s.FontWeight(600), s.TextColor(palette.OnSurface),
					)
					components.Chip("v"+env.AppVersion(), components.TonePrimary)
				})
				ui.Text(locales.QuoteFlowDescription()).Style(
					s.FontSize(design.FontSmall), s.TextColor(palette.OnSurfaceVariant),
				)
			})
		})

		components.Divider()

		components.KVRow(locales.AppAuthor(), func() {
			ui.Text(AppAuthor).Style(s.FontSize(design.FontSmall), s.TextColor(palette.OnSurface))
		})
		components.KVRow(locales.AppRepository(), func() {
			ui.Link(RepoURL, RepoURL).Style(s.FontSize(design.FontSmall), s.TextColor(palette.Primary))
		})
		components.KVRow(locales.AppLicense(), func() {
			ui.Text(LicenseName).Style(s.FontSize(design.FontSmall), s.TextColor(palette.OnSurface))
		})
		components.KVRow(locales.SettingsInterface(), func() {
			ui.Text(locales.AppMyGoVersion(platform.MyGoVersionText())).Style(
				s.FontSize(design.FontSmall), s.TextColor(palette.OnSurface),
			)
		})
		components.KVRow(locales.UpdateCompile(), func() {
			ui.Text(locales.AppGoVersion(platform.GoVersion(), platform.PlatformName())).Style(
				s.FontSize(design.FontSmall), s.TextColor(palette.OnSurfaceVariant),
			)
		})

		components.Divider()
		updateRow(env)
	})
}

// updateRow 是检查更新与安装更新那一行。
//
// 参数 env 提供更新状态与动作。
func updateRow(env Env) {
	palette := design.PaletteOf()

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(locales.UpdateVersionNote()).Style(
				s.FontSize(design.FontBody), s.FontWeight(600), s.TextColor(palette.OnSurface),
			)
			ui.Dynamic(func() {
				switch {
				case !env.UpdateSupported():
					components.Subtitle(locales.UpdateNotSupportedDev())
				case env.UpdateInstalling().Get():
					components.Subtitle(locales.UpdateDownloading(int(env.UpdateProgress().Get() * 100)))
				case env.UpdateVersion().Get() != "":
					components.Subtitle(locales.UpdateNewVersionHint(env.UpdateVersion().Get()))
				default:
					components.Subtitle(locales.UpdateUpdatesFrom(UpdateHost))
				}
			})
		})

		ui.Dynamic(func() {
			switch {
			case !env.UpdateSupported():
				components.OutlinedButton("settings-check-update", locales.UpdateCheck(), nil, nil).Disabled(true)
			case env.UpdateInstalling().Get():
				components.BusyButton(locales.UpdateUpdating())
			case env.UpdateVersion().Get() != "":
				components.FilledButton("settings-install-update", locales.UpdateInstallRestart(), nil, env.InstallUpdate)
			default:
				checking := env.UpdateChecking().Get()
				label := locales.UpdateCheck()
				if checking {
					label = locales.UpdateChecking()
				}
				components.OutlinedButton("settings-check-update", label, nil, func() { env.CheckUpdates(true) }).
					Disabled(func() bool { return env.UpdateChecking().Get() })
			}
		})
	})

	ui.Show(func() bool { return env.UpdateInstalling().Get() }, func() {
		ui.ProgressBar(func() float64 { return env.UpdateProgress().Get() }).
			Style(s.Width(s.Fill), s.Height(4))
	})
	ui.Show(func() bool { return env.UpdateError().Get() != "" }, func() {
		ui.Text(func() string { return env.UpdateError().Get() }).Style(
			s.FontSize(design.FontCaption), s.TextColor(palette.Error),
		)
	})

	// 有新版本时先看新版本说明，否则看当前版本的发布说明。
	ui.Dynamic(func() {
		version := env.UpdateVersion().Get()
		notes := env.UpdateNotes().Get()
		release := env.ReleaseNotes().Get()
		switch {
		case notes != "" && version != "":
			ui.Text(locales.UpdateWhatNew(version)).Style(
				s.FontSize(design.FontCaption), s.FontWeight(600), s.TextColor(palette.OnSurfaceVariant),
			)
			ui.Text(notesText(notes, 6)).Style(
				s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
				s.LineHeight(1.65),
			)
		case release != "":
			ui.Text(locales.UpdateThisRelease(env.AppVersion())).Style(
				s.FontSize(design.FontCaption), s.FontWeight(600), s.TextColor(palette.OnSurfaceVariant),
			)
			ui.Text(notesText(release, 8)).Style(
				s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
				s.LineHeight(1.65),
			)
		}
	})
}

// notesText 把 CHANGELOG 的 Markdown 列表转成界面上的一行行文本。
//
// 参数 markdown 是发布说明，maxLines 是最多显示几行。
func notesText(markdown string, maxLines int) string {
	lines := strings.Split(strings.TrimSpace(markdown), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = strings.TrimPrefix(line, "- ")
		line = strings.TrimPrefix(line, "* ")
		out = append(out, "· "+line)
	}
	if len(out) > maxLines {
		out = append(out[:maxLines], "…")
	}
	return strings.Join(out, "\n")
}
