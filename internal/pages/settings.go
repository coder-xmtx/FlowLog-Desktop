package pages

import (
	"strings"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/platform"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 应用自述
const (
	Author     = "Mixsu"
	RepoURL    = "https://github.com/coder-xmtx/FlowLog-Desktop"
	License    = "MIT"
	UpdateHost = "GitHub Releases"
)

// Settings 是设置页：外观、账户与数据；关于本应用的信息在最后
func Settings(a *app.App) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		components.PageHeader(locales.SettingsTitle(), func() string {
			return locales.SettingsAppearanceDescription()
		}, nil)

		ui.ScrollView().Style(s.Grow(1), s.Padding(6, 32, 28), s.Gap(16)).Children(func() {
			settingsAccount(a)
			settingsAppearance(a)
			settingsLanguage(a)
			settingsData(a)
			settingsShortcuts()
			settingsAbout(a)
		})
	})
}

// settingsAccount 是称呼。
func settingsAccount(a *app.App) {
	p := design.PaletteOf()
	components.SectionCard(locales.SettingsAccount(), "", func() {
		name := ui.NewSignal(a.Settings.Peek().UserName)
		ui.Watch(func() string { return a.Settings.Get().UserName }, func(v, _ string) {
			if name.Peek() != v {
				name.Set(v)
			}
		})

		save := func() {
			st := a.Settings.Peek()
			st.UserName = strings.TrimSpace(name.Peek())
			a.Settings.Set(st)
			a.SaveSettings()
			a.Toast(locales.CommonSaved(), locales.SettingsDisplayNameUpdated())
		}

		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			in := ui.TextInput(name).
				MaxLength(24).Placeholder(locales.SettingsDisplayNamePlaceholder())
			in.OnSubmit(save)
			in.Label(locales.SettingsDisplayName()).Key("settings-name").
				Style(s.Height(design.ControlHeight), s.Grow(1))
			components.FilledButton("save-name", locales.CommonSave(), nil, save)
		})
		ui.Text(locales.SettingsDisplayNameDescription()).Style(
			s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
	})
}

// themeIndex 把设置里的主题名换成分段控件的下标。
func themeIndex(theme string) int {
	switch theme {
	case settings.ThemeLight:
		return 1
	case settings.ThemeSystem:
		return 2
	}
	return 0
}

// themeAt 把下标换回主题名。
func themeAt(i int) string {
	switch i {
	case 1:
		return settings.ThemeLight
	case 2:
		return settings.ThemeSystem
	}
	return settings.ThemeDark
}

// settingsAppearance 是深色 / 浅色 / 跟随系统。
func settingsAppearance(a *app.App) {
	p := design.PaletteOf()
	components.SectionCard(locales.SettingsAppearance(), "", func() {
		choice := ui.NewSignal(themeIndex(a.Settings.Peek().Theme))
		ui.Watch(func() string { return a.Settings.Get().Theme }, func(v, _ string) {
			if i := themeIndex(v); choice.Peek() != i {
				choice.Set(i)
			}
		})
		ui.Watch(choice.Get, func(i int, _ int) {
			if themeAt(i) != a.Settings.Peek().Theme {
				a.SetTheme(themeAt(i))
			}
		})
		components.IconSegmentedButton("settings-theme", choice, 400,
			components.SegmentOption{Icon: icon.Moon, Label: locales.SettingsThemeDark()},
			components.SegmentOption{Icon: icon.Sun, Label: locales.SettingsThemeLight()},
			components.SegmentOption{Icon: icon.Monitor, Label: locales.SettingsThemeSystem()},
		)
		ui.Text(locales.SettingsThemeDescription()).Style(
			s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
	})
}

// settingsLanguage 是界面语言：中文（默认）与英文。
func settingsLanguage(a *app.App) {
	p := design.PaletteOf()
	components.SectionCard(locales.SettingsLanguage(), "", func() {
		choice := ui.NewSignal(0)
		if a.Settings.Peek().Language == lang.English {
			choice.Set(1)
		}
		ui.Watch(func() string { return a.Settings.Get().Language }, func(v, _ string) {
			i := 0
			if v == lang.English {
				i = 1
			}
			if choice.Peek() != i {
				choice.Set(i)
			}
		})
		ui.Watch(choice.Get, func(i int, _ int) {
			tag := lang.Chinese
			if i == 1 {
				tag = lang.English
			}
			if a.Settings.Peek().Language != tag {
				a.SetLanguage(tag)
			}
		})
		components.IconSegmentedButton("settings-lang", choice, 400,
			components.SegmentOption{Icon: icon.Globe, Label: locales.SettingsLanguageChinese()},
			components.SegmentOption{Icon: icon.LetterA, Label: locales.SettingsLanguageEnglish()},
		)
		ui.Text(locales.SettingsLanguageHint()).Style(
			s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
	})
}

// settingsData 是数据库信息、备份与自动备份。
func settingsData(a *app.App) {
	c := ui.Current()
	p := design.PaletteOf()
	path := a.Store.Path()

	components.SectionCard(locales.SettingsData(), locales.SettingsLocalDB(), func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				days, entries, points, todos := a.Summary()
				return locales.StudyDurationSummary(days, entries, points, todos)
			}).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurface))
			ui.Spacer()
			ui.Text(app.FormatSize(a.Store.Size())).Style(
				s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
		})

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Padding(9, 12), s.Radius(design.RadiusSM),
				s.Background(s.LightDark(design.Light().SurfaceContainer, design.Dark().SurfaceContainerHigh))).Children(func() {
				ui.Text(path).Style(s.FontSize(design.FontCaption), s.Font("monospace"),
					s.SingleLine(true), s.TextColor(p.OnSurfaceVariant)).Selectable().Tooltip(path)
			})
			components.OutlinedButton("copy-db-path", locales.CommonCopyPath(), icon.Copy, func() {
				c.WriteClipboard(path)
				a.Toast(locales.CommonPathCopied(), path)
			})
		})

		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			components.OutlinedButton("export-backup", locales.BackupExport(), icon.Download, a.ExportBackup)
			components.OutlinedButton("restore-backup", locales.BackupRestore(), icon.Upload, a.ChooseBackup)
		})

		ui.Text(locales.BackupDescription()).Style(
			s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.6))

		autoBackupRow(a)
	})
}

// autoBackupRow 是「自动备份」那一块：开关、保留份数、最近一次备份与手动备份。
func autoBackupRow(a *app.App) {
	p := design.PaletteOf()
	components.Divider()

	auto := ui.NewSignal(a.Settings.Peek().AutoBackup)
	keep := ui.NewSignal(float64(a.Settings.Peek().BackupKeep))
	ui.Watch(func() settings.Settings { return a.Settings.Get() }, func(v, _ settings.Settings) {
		if auto.Peek() != v.AutoBackup {
			auto.Set(v.AutoBackup)
		}
		if keep.Peek() != float64(v.BackupKeep) {
			keep.Set(float64(v.BackupKeep))
		}
	})
	ui.Watch(auto.Get, func(v bool, _ bool) {
		st := a.Settings.Peek()
		if st.AutoBackup != v {
			st.AutoBackup = v
			a.Settings.Set(st)
			a.SaveSettings()
		}
	})
	ui.Watch(keep.Get, func(v float64, _ float64) {
		st := a.Settings.Peek()
		n := int(v)
		if st.BackupKeep != n {
			st.BackupKeep = n
			a.Settings.Set(st)
			a.SaveSettings()
		}
	})

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(locales.BackupAuto()).Style(s.FontSize(design.FontBody), s.FontWeight(600), s.TextColor(p.OnSurface))
		ui.Switch(auto, "").Key("backup-switch").
			Label(locales.BackupAutoEnable()).Tooltip(locales.BackupAutoDailyFirstLaunch())
		ui.Text(locales.BackupAutoDaily()).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
		ui.Spacer()

		// 「保留 N 份」：步进器绑定本地信号，改动写回设置。
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(locales.CommonKeep()).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
			ui.NumberInput(keep, settings.BackupKeepMin, settings.BackupKeepMax, 1).Label(locales.BackupKeepCount()).Style(s.Width(120))
			ui.Text(locales.BackupCopiesUnit()).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
		})
	})

	status := ui.NewMemoFunc(func() string {
		a.BackupSeq.Get()
		line, _ := a.BackupStatus()
		return line
	}, func(x, y string) bool { return x == y })
	dir, _ := a.BackupStatus()

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Text(status).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant),
			s.SingleLine(true), s.Grow(1)).Tooltip(dir)
		components.TextButton("backup-now", locales.BackupNow(), a.BackupNow)
	})
}

// settingsShortcuts 列出快捷键。
func settingsShortcuts() {
	p := design.PaletteOf()
	keys := []struct{ Key, What string }{
		{platform.CmdName + " + N", locales.HomeWriteEntry()},
		{platform.CmdName + " + 1…5", locales.NavBreadcrumb()},
		{platform.CmdName + " + F", locales.StudySearchHint()},
		{platform.CmdName + " + Enter", locales.StudySaveCurrentEntry()},
		{"Esc", locales.CommonCloseDialog()},
	}
	components.SectionCard(locales.SettingsShortcuts(), "", func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			for _, k := range keys {
				components.KVRow(k.Key, func() {
					ui.Text(k.What).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant))
				})
			}
		})
	})
}

// settingsAbout 是应用信息与更新。
func settingsAbout(a *app.App) {
	p := design.PaletteOf()
	components.SectionCard(locales.SettingsAbout(), "", func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			if bmp := components.AppIcon(); bmp != nil {
				ui.Image(bmp).Style(s.Width(56), s.Height(56), s.NoShrink(true))
			}
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Baseline)).Children(func() {
					ui.Text(locales.AppName()).Style(s.FontSize(design.FontHero), s.FontWeight(600), s.TextColor(p.OnSurface))
					ui.Show(func() bool { return !lang.IsEnglish() }, func() {
						// 中文界面下补一行英文名；英文界面下它和上面那行重复。
						ui.Text(mygo.App.Name).Style(s.FontSize(design.FontSmall), s.TextColor(p.OnSurfaceVariant))
					})
					components.Chip("v"+mygo.App.Version(), components.TonePrimary)
				})
				ui.Text(locales.QuoteFlowDescription()).Style(
					s.FontSize(design.FontSmall), s.TextColor(p.OnSurfaceVariant))
			})
		})

		components.Divider()

		components.KVRow(locales.AppAuthor(), func() {
			ui.Text(Author).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurface))
		})
		components.KVRow(locales.AppRepository(), func() {
			ui.Link(RepoURL, RepoURL).Style(s.FontSize(design.FontBody), s.TextColor(p.Primary))
		})
		components.KVRow(locales.AppLicense(), func() {
			ui.Text(License).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurface))
		})
		components.KVRow(locales.SettingsInterface(), func() {
			ui.Text(locales.AppMyGoVersion(platform.MyGoVersionText())).
				Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurface))
		})
		components.KVRow(locales.UpdateCompile(), func() {
			ui.Text(locales.AppGoVersion(platform.GoVersion(), platform.PlatformName())).
				Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant))
		})

		components.Divider()
		updateRow(a)
	})
}

// updateRow 是「检查更新 / 安装更新」那一块。
func updateRow(a *app.App) {
	p := design.PaletteOf()

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(locales.UpdateVersionNote()).Style(
				s.FontSize(design.FontBody), s.FontWeight(600), s.TextColor(p.OnSurface))
			ui.Dynamic(func() {
				installing := a.Update.Installing.Get()
				version := a.Update.Version.Get()
				switch {
				case !app.UpdateSupported():
					ui.Text(locales.UpdateNotSupportedDev()).Style(
						s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
				case installing:
					ui.Text(locales.UpdateDownloading(int(a.Update.Progress.Get()*100))).Style(
						s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
				case version != "":
					ui.Text(locales.UpdateNewVersionHint(version)).Style(
						s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
				default:
					ui.Text(locales.UpdateUpdatesFrom(UpdateHost)).Style(
						s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
				}
			})
		})

		ui.Dynamic(func() {
			installing := a.Update.Installing.Get()
			version := a.Update.Version.Get()
			switch {
			case !app.UpdateSupported():
				b := components.OutlinedButton("check-update", locales.UpdateCheck(), nil, nil)
				b.Disabled(true)
			case installing:
				// 检查按钮变成「更新中」，进度条只留下面那一条。
				components.BusyButton(locales.UpdateUpdating())
			case version != "":
				components.FilledButton("install-update", locales.UpdateInstallRestart(), nil, a.InstallUpdate)
			default:
				label := func() string {
					if a.Update.Checking.Get() {
						return locales.UpdateChecking()
					}
					return locales.UpdateCheck()
				}
				b := components.OutlinedButton("check-update", label, nil, func() { a.CheckUpdates(true) })
				b.Disabled(func() bool { return a.Update.Checking.Get() })
			}
		})
	})

	ui.Show(func() bool { return a.Update.Installing.Get() }, func() {
		ui.ProgressBar(func() float64 { return a.Update.Progress.Get() }).Style(s.Width(s.Fill), s.Height(4))
	})
	ui.Show(func() bool { return a.Update.Err.Get() != "" }, func() {
		ui.Text(func() string { return a.Update.Err.Get() }).Style(
			s.FontSize(design.FontCaption), s.TextColor(p.Error))
	})

	// 有新版本时先看新版本的说明，否则看当前版本更新了什么。
	ui.Dynamic(func() {
		version := a.Update.Version.Get()
		notes := a.Update.Notes.Get()
		release := a.ReleaseNotes.Get()
		switch {
		case notes != "" && version != "":
			ui.Text(locales.UpdateWhatNew(version)).Style(
				s.FontSize(design.FontCaption), s.FontWeight(600), s.TextColor(p.OnSurfaceVariant))
			ui.Text(notesText(notes, 6)).Style(
				s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.65))
		case release != "":
			ui.Text(locales.UpdateThisRelease(mygo.App.Version())).Style(
				s.FontSize(design.FontCaption), s.FontWeight(600), s.TextColor(p.OnSurfaceVariant))
			ui.Text(notesText(release, 8)).Style(
				s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.65))
		}
	})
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
