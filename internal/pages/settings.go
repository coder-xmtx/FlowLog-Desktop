package pages

import (
	"fmt"
	"strings"

	"flowlog-desktop/internal/app"
	design "flowlog-desktop/internal/design"
	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/shared/lang"
	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo/ui"
)

// Settings 是设置页：外观、账户与数据；关于本应用的信息在最后
func Settings(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)
	days, entries, points, todos := a.Summary()

	ui.Column(c).Grow(1).MinWidth(0).Children(func() {
		design.PageHeader(c, locales.SettingsTitle(), locales.SettingsAppearanceDescription(), nil)

		ui.Scroll(c).Grow(1).Padding(6, 32, 28).Gap(16).Children(func() {
			settingsAccount(c, a)
			settingsAppearance(c, a)
			settingsLanguage(c, a)
			settingsData(c, a, days, entries, points, todos)
			settingsShortcuts(c)
			settingsAbout(c, a)
		})
		_ = p
	})
}

// settingsAccount 是称呼。
func settingsAccount(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)
	design.SectionCard(c, locales.SettingsAccount(), "", func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			in := ui.TextInput(c.Key("settings-name"), &a.Settings.UserName).
				Label(locales.SettingsDisplayName()).MaxLength(24).Placeholder(locales.SettingsDisplayNamePlaceholder()).Height(design.ControlHeight).Grow(1)
			if in.Submitted() {
				a.SaveSettings()
				a.Toast(locales.CommonSaved(), locales.SettingsDisplayNameUpdated())
			}
			design.FilledButton(c, "save-name", locales.CommonSave(), nil, func() {
				a.SaveSettings()
				a.Toast(locales.CommonSaved(), locales.SettingsDisplayNameUpdated())
			})
		})
		ui.Text(c, locales.SettingsDisplayNameDescription()).
			FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
	})
}

// settingsAppearance 是深色 / 浅色 / 跟随系统。
func settingsAppearance(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)
	design.SectionCard(c, locales.SettingsAppearance(), "", func() {
		// 分段控件绑定下标；Changed 报告新选择，此时 choice 已是新值。
		choice := 0
		switch a.Settings.Theme {
		case model.ThemeLight:
			choice = 1
		case model.ThemeSystem:
			choice = 2
		}
		seg := design.IconSegmented(c, "settings-theme", &choice, 400,
			design.SegmentOption{Icon: design.IconMoon, Label: locales.SettingsThemeDark()},
			design.SegmentOption{Icon: design.IconSun, Label: locales.SettingsThemeLight()},
			design.SegmentOption{Icon: design.IconMonitor, Label: locales.SettingsThemeSystem()},
		)
		if seg.Changed() {
			theme := model.ThemeDark
			switch choice {
			case 1:
				theme = model.ThemeLight
			case 2:
				theme = model.ThemeSystem
			}
			a.SetTheme(theme)
		}
		ui.Text(c, locales.SettingsThemeDescription()).
			FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
	})
}

// settingsLanguage 是界面语言：中文（默认）与英文。
func settingsLanguage(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)
	design.SectionCard(c, locales.SettingsLanguage(), "", func() {
		choice := 0
		if a.Settings.Language == lang.English {
			choice = 1
		}
		seg := design.IconSegmented(c, "settings-lang", &choice, 400,
			design.SegmentOption{Icon: design.IconGlobe, Label: locales.SettingsLanguageChinese()},
			design.SegmentOption{Icon: design.IconLetterA, Label: locales.SettingsLanguageEnglish()},
		)
		if seg.Changed() {
			if choice == 1 {
				a.SetLanguage(lang.English)
			} else {
				a.SetLanguage(lang.Chinese)
			}
		}
		ui.Text(c, locales.SettingsLanguageHint()).
			FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
	})
}

// settingsData 是数据库信息、备份与自动备份。
//
// 参数 days、entries、points、todos 是全库的规模统计。
func settingsData(c *ui.Context, a *app.App, days, entries, points, todos int) {
	p := design.PaletteOf(c)
	path := a.Store.Path()

	design.SectionCard(c, locales.SettingsData(), locales.SettingsLocalDB(), func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.StudyDurationSummary(days, entries, points, todos)).FontSize(design.FontBody).TextColor(p.OnSurface)
			ui.Spacer(c)
			ui.Text(c, app.FormatSize(a.Store.Size())).FontSize(design.FontCaption).
				TextColor(p.OnSurfaceVariant)
		})

		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Grow(1).Padding(9, 12).Radius(design.RadiusSM).
				Background(p.SurfaceContainer).Children(func() {
				ui.Text(c, path).FontSize(design.FontCaption).Font("monospace").
					Selectable().SingleLine().Tooltip(path).TextColor(p.OnSurfaceVariant)
			})
			design.OutlinedButton(c, "copy-db-path", locales.CommonCopyPath(), design.IconCopy, func() {
				c.WriteClipboard(path)
				a.Toast(locales.CommonPathCopied(), path)
			})
		})

		ui.Row(c).Gap(8).Wrap().Children(func() {
			design.OutlinedButton(c, "export-backup", locales.BackupExport(), design.IconDownload, a.ExportBackup)
			design.OutlinedButton(c, "restore-backup", locales.BackupRestore(), design.IconUpload, a.ChooseBackup)
		})

		ui.Text(c, locales.BackupDescription()).
			FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant).LineHeight(1.6)

		autoBackupRow(c, a)
	})
}

// autoBackupRow 是「自动备份」那一块：开关、保留份数、最近一次备份与手动备份。
func autoBackupRow(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)
	design.Divider(c)

	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, locales.BackupAuto()).FontSize(design.FontBody).FontWeight(600).TextColor(p.OnSurface)

		// Switch 直接绑定设置字段；OnChange 在绑定值写入之后才跑，写库即可。
		sw := ui.Switch(c.Key("backup-switch"), &a.Settings.AutoBackup).
			Label(locales.BackupAutoEnable()).Tooltip(locales.BackupAutoDailyFirstLaunch())
		sw.OnChange(a.SaveSettings)

		ui.Text(c, locales.BackupAutoDaily()).FontSize(design.FontCaption).
			TextColor(p.OnSurfaceVariant)
		ui.Spacer(c)

		// 「保留 N 份」：NumberInput 绑定 float64，本地副本每帧从设置推出。
		keep := float64(a.Settings.BackupKeep)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.CommonKeep()).FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
			design.NumberField(c, "backup-keep", &keep,
				model.BackupKeepMin, model.BackupKeepMax, 1, 56, func() {
					a.Settings.BackupKeep = int(keep)
					a.SaveSettings()
				})
			ui.Text(c, locales.BackupCopiesUnit()).FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
		})
	})

	line, dir := a.BackupStatus()
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, line).FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant).
			SingleLine().Grow(1).Tooltip(dir)
		design.TextButton(c, "backup-now", locales.BackupNow(), a.BackupNow)
	})
}

// settingsShortcuts 列出快捷键。
func settingsShortcuts(c *ui.Context) {
	p := design.PaletteOf(c)
	keys := []struct{ Key, What string }{
		{app.CmdName + " + N", locales.HomeWriteEntry()},
		{app.CmdName + " + 1…5", locales.NavBreadcrumb()},
		{app.CmdName + " + F", locales.StudySearchHint()},
		{app.CmdName + " + Enter", locales.StudySaveCurrentEntry()},
		{"Esc", locales.CommonCloseDialog()},
	}
	design.SectionCard(c, locales.SettingsShortcuts(), "", func() {
		ui.Column(c).Gap(2).Children(func() {
			for _, k := range keys {
				design.KVRow(c, k.Key, func() {
					ui.Text(c, k.What).FontSize(design.FontBody).TextColor(p.OnSurfaceVariant)
				})
			}
		})
	})
}

// settingsAbout 是应用信息与更新。
func settingsAbout(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)
	design.SectionCard(c, locales.SettingsAbout(), "", func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			if bmp := app.Icon(); bmp != nil {
				ui.Image(c, bmp).Size(56, 56).Radius(0).Shrink(0)
			}
			ui.Column(c).Gap(4).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
					ui.Text(c, locales.AppName()).FontSize(design.FontHero).FontWeight(600).
						TextColor(p.OnSurface)
					if !lang.IsEnglish() {
						// 中文界面下补一行英文名；英文界面下它和上面那行重复。
						ui.Text(c, app.NameEn).FontSize(design.FontSmall).TextColor(p.OnSurfaceVariant)
					}
					design.Chip(c, "v"+app.Version, design.TonePrimary)
				})
				ui.Text(c, locales.QuoteFlowDescription()).FontSize(design.FontSmall).TextColor(p.OnSurfaceVariant)
			})
		})

		design.Divider(c)

		design.KVRow(c, locales.AppAuthor(), func() {
			ui.Text(c, app.Author).FontSize(design.FontBody).TextColor(p.OnSurface)
		})
		design.KVRow(c, locales.AppRepository(), func() {
			ui.Link(c, app.RepoURL, app.RepoURL).FontSize(design.FontBody).
				TextColor(p.Primary)
		})
		design.KVRow(c, locales.AppLicense(), func() {
			ui.Text(c, app.License).FontSize(design.FontBody).TextColor(p.OnSurface)
		})
		design.KVRow(c, locales.SettingsInterface(), func() {
			ui.Text(c, locales.AppMyGoVersion(app.MyGoVersionText())).
				FontSize(design.FontBody).TextColor(p.OnSurface)
		})
		design.KVRow(c, locales.UpdateCompile(), func() {
			ui.Text(c, locales.AppGoVersion(app.GoVersion(), app.PlatformName())).
				FontSize(design.FontBody).TextColor(p.OnSurfaceVariant)
		})

		design.Divider(c)
		updateRow(c, a)
	})
}

// updateRow 是「检查更新 / 安装更新」那一块。
func updateRow(c *ui.Context, a *app.App) {
	p := design.PaletteOf(c)

	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Gap(3).Grow(1).MinWidth(0).Children(func() {
			ui.Text(c, locales.UpdateVersionNote()).FontSize(design.FontBody).FontWeight(600).TextColor(p.OnSurface)
			switch {
			case !app.UpdateSupported():
				ui.Text(c, locales.UpdateNotSupportedDev()).
					FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
			case a.Update.Installing:
				ui.Text(c, locales.UpdateDownloading(int(a.Update.Progress*100))).
					FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
			case a.Update.Version != "":
				ui.Text(c, locales.UpdateNewVersionHint(a.Update.Version)).
					FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
			default:
				ui.Text(c, locales.UpdateUpdatesFrom(app.UpdateHost)).
					FontSize(design.FontCaption).TextColor(p.OnSurfaceVariant)
			}
		})

		switch {
		case !app.UpdateSupported():
			design.OutlinedButton(c, "check-update", locales.UpdateCheck(), nil, nil).Disabled(true)
		case a.Update.Installing:
			// 检查按钮变成「更新中」，进度条只留下面那一条。
			design.BusyButton(c, locales.UpdateUpdating())
		case a.Update.Version != "":
			design.FilledButton(c, "install-update", locales.UpdateInstallRestart(), nil, a.InstallUpdate)
		default:
			label := locales.UpdateCheck()
			if a.Update.Checking {
				label = locales.UpdateChecking()
			}
			b := design.OutlinedButton(c, "check-update", label, nil, func() { a.CheckUpdates(true) })
			b.Disabled(a.Update.Checking)
		}
	})

	if a.Update.Installing {
		ui.Progress(c, a.Update.Progress).FillWidth().Height(4)
	}
	if a.Update.Err != "" {
		ui.Text(c, a.Update.Err).FontSize(design.FontCaption).TextColor(p.Error)
	}

	// 有新版本时先看新版本的说明，否则看当前版本更新了什么。
	switch {
	case a.Update.Notes != "" && a.Update.Version != "":
		ui.Text(c, locales.UpdateWhatNew(a.Update.Version)).FontSize(design.FontCaption).
			FontWeight(600).TextColor(p.OnSurfaceVariant)
		ui.Text(c, notesText(a.Update.Notes, 6)).FontSize(design.FontCaption).
			TextColor(p.OnSurfaceVariant).LineHeight(1.65)
	case a.ReleaseNotes != "":
		ui.Text(c, locales.UpdateThisRelease(app.Version)).FontSize(design.FontCaption).
			FontWeight(600).TextColor(p.OnSurfaceVariant)
		ui.Text(c, notesText(a.ReleaseNotes, 8)).FontSize(design.FontCaption).
			TextColor(p.OnSurfaceVariant).LineHeight(1.65)
	}
}

// notesText 把 CHANGELOG 的 Markdown 列表转成界面上的普通文本。
func notesText(md string, max int) string {
	lines := strings.Split(strings.TrimSpace(md), "\n")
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
	if len(out) > max {
		out = append(out[:max], "…")
	}
	return strings.Join(out, "\n")
}

// 让 fmt 在只有格式化字符串的地方也能被用到。
var _ = fmt.Sprintf
