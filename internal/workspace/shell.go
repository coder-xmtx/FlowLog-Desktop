package workspace

import (
	"strings"
	"time"

	"flowlog-desktop/internal/features/documents"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Root 是窗口的内容函数：窗口打开时运行一次，之后由信号驱动。
//
// 参数 deps 是外壳需要的依赖（各 feature 的服务、时钟、反馈中心等）。
// 它负责主题、界面语言、全局弹层与标题栏，并把三个模式的页面组装起来。
func Root(deps Deps) {
	window := ui.Current()

	// 主题：设置的明暗偏好叠加系统的深浅，跟着两边变化。
	darkNow := func() bool {
		switch deps.Settings.Settings().Get().Theme {
		case settings.ThemeLight:
			return false
		case settings.ThemeDark:
			return true
		}
		return window.Theme().Dark
	}
	window.SetTheme(design.Theme(design.For(ui.Untrack(darkNow)), ui.Untrack(window.Preferences)))
	ui.Watch(darkNow, func(dark bool, _ bool) {
		window.SetTheme(design.Theme(design.For(dark), ui.Untrack(window.Preferences)))
	})

	// 界面语言：语言一变就整棵界面重建，所有静态文案跟着换。
	// 旧版本用 Router.Replace 触发重建，但 MyGo 对同一地址是空操作，导致切换
	// 语言后当前页面还是旧语言；这里用记忆值与 ui.Dynamic 显式重建。
	language := ui.NewMemoFunc(func() settings.Language {
		return deps.Settings.Settings().Get().Language
	}, func(left, right settings.Language) bool { return left == right })
	ui.Watch(language.Get, func(current settings.Language, _ settings.Language) {
		mygo.App.SetLocale(string(current))
	})

	flushToasts(deps)
	ui.Watch(deps.Feedback.ConfirmOpen().Get, func(open bool, wasOpen bool) {
		if wasOpen && !open {
			deps.Feedback.CancelPending()
		}
	})
	ui.Watch(func() string { return deps.Clock.Today.Get() }, func(_, _ string) {
		deps.Studylog.EnsureToday()
	})

	mode := ui.NewSignal(ModeRecords)
	recordsPage := ui.NewSignal(RecordsOverview)

	openMode := func(next Mode) {
		mode.Set(next)
		if next == ModeRecords {
			recordsPage.Set(RecordsOverview)
		}
	}
	openRecordsPage := func(next RecordsPage) {
		mode.Set(ModeRecords)
		recordsPage.Set(next)
	}
	installShortcuts(deps, mode, openMode, openRecordsPage)

	root := ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(design.PaletteOf().Background),
		// 内容整体让出标题栏的高度，标题栏再盖在最上面。
		s.Padding(design.TitleBarHeight, 0, 0, 0),
	)

	root.Children(func() {
		ui.Dynamic(func() {
			// 语言变化时重建整棵界面。
			_ = language.Get()

			ui.Row().Style(s.Grow(1), s.Align(s.Stretch)).Children(func() {
				ui.Dynamic(func() {
					switch mode.Get() {
					case ModeDocuments:
						documents.Page(deps.Documents)
					case ModeSettings:
						settings.Page(deps.Settings, deps.SettingsEnv)
					default:
						recordsMode(deps, recordsPage)
					}
				})
			})

			// 全局弹层写在模式内容之后：它们由 MyGo 的层叠加在内容之上。
			confirmDialog(deps)
			onboardingDialog(deps)

			// 标题栏画在所有弹层之上：否则编辑弹窗的遮罩会挡住拖动与窗口按钮。
			ui.Overlay(func() {
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0),
				).Children(func() {
					ui.Dynamic(func() {
						TitleBar(deps, mode.Get(), func(next Mode) {
							switch next {
							case ModeDocuments:
								mode.Set(ModeDocuments)
							case ModeSettings:
								mode.Set(ModeSettings)
							default:
								openMode(ModeRecords)
							}
						})
					})
				})
			})
		})
	})
}

// flushToasts 把反馈中心攒下的提示交给窗口展示。
//
// 参数 deps 提供反馈中心；提示由 MyGo 的 toast 层负责排版与自动消失。
func flushToasts(deps Deps) {
	window := ui.Current()
	drain := func() {
		for _, item := range deps.Feedback.TakeToasts() {
			toastType := ""
			if item.Tone == "error" {
				toastType = "error"
			}
			window.AddToast(ui.Toast{
				ID:          item.Title,
				Title:       item.Title,
				Description: item.Description,
				Type:        toastType,
				Action:      item.Action,
				OnAction:    item.OnAction,
				Timeout:     4 * time.Second,
			})
		}
	}
	drain()
	ui.Watch(func() int { return deps.Feedback.ToastSeq().Get() }, func(_, _ int) { drain() })
}

// installShortcuts 注册窗口级快捷键。
//
// 参数 deps 提供各服务，mode 是当前模式，openMode 与 openRecordsPage
// 负责切换模式与页面。
func installShortcuts(deps Deps, mode *ui.Signal[Mode], openMode func(Mode), openRecordsPage func(RecordsPage)) {
	ui.Shortcut(ui.Cmd, ui.Key1, func() { openMode(ModeRecords) })
	ui.Shortcut(ui.Cmd, ui.Key2, func() { openMode(ModeDocuments) })
	ui.Shortcut(ui.Cmd, ui.Key3, func() { openMode(ModeSettings) })

	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		if mode.Peek() == ModeDocuments {
			deps.Documents.NewDocument()
			return
		}
		openRecordsPage(RecordsStudy)
		deps.Studylog.OpenEditor(deps.Clock.Today.Peek(), "")
	})

	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		if mode.Peek() == ModeDocuments {
			return
		}
		openRecordsPage(RecordsStudy)
		deps.Studylog.FocusSearch().Set(true)
	})

	ui.Shortcut(ui.Cmd, ui.KeyS, func() {
		if mode.Peek() == ModeDocuments {
			deps.Documents.Save()
			return
		}
		if deps.Studylog.Editor().Open.Peek() {
			deps.Studylog.SaveEditor()
			return
		}
		if deps.Journal.Editor().Open.Peek() {
			deps.Journal.SaveEditor()
		}
	})
}

// confirmDialog 是全局确认框：删除记录、恢复备份、放弃未保存的修改都用它。
//
// 参数 deps 提供反馈中心；弹窗内容来自当前请求。
func confirmDialog(deps Deps) {
	palette := design.PaletteOf()
	ui.Dialog(deps.Feedback.ConfirmOpen(), func(panel ui.Element) {
		request := ui.Untrack(deps.Feedback.Request().Get)
		panel.Style(s.Width(420), s.Gap(16))
		ui.Text(request.Title).Style(
			s.FontSize(design.FontHeading), s.FontWeight(600),
			s.TextColor(palette.OnSurface), s.LineHeight(1.3),
		)
		ui.Text(request.Message).Style(
			s.FontSize(design.FontBody), s.TextColor(palette.OnSurfaceVariant),
			s.LineHeight(design.BodyLineHeight),
		)
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Spacer()
			components.TextButton("confirm-cancel", request.CancelLabel, func() {
				deps.Feedback.ResolveConfirm(false)
			})
			if request.Danger {
				components.DangerButton("confirm-yes", request.ConfirmLabel, func() {
					deps.Feedback.ResolveConfirm(true)
				})
			} else {
				components.FilledButton("confirm-yes", request.ConfirmLabel, nil, func() {
					deps.Feedback.ResolveConfirm(true)
				})
			}
		})
	})
}

// onboardingDialog 是首次启动的称呼引导。
//
// 旧版本在视图创建时用 ui.Watch 监听弹窗开关，Watch 立即执行一次，
// 把“还没打开”误当成“已经关闭”，于是立刻写入了 Onboarded=true，
// 引导永远不出现。这里改为直接读设置：只要还没完成引导就显示。
//
// 参数 deps 提供设置服务与反馈中心。
func onboardingDialog(deps Deps) {
	palette := design.PaletteOf()
	ui.Show(func() bool { return !deps.Settings.Settings().Get().OnboardingDone }, func() {
		open := ui.NewSignal(true)
		displayName := ui.NewSignal("")
		problem := ui.NewSignal("")

		// 不允许点遮罩或按 Esc 跳过：首次引导要么开始，要么明确点“以后再说”。
		ui.Watch(open.Get, func(value bool, _ bool) {
			if !value {
				open.Set(true)
			}
		})

		finish := func() {
			name := displayName.Get()
			if strings.TrimSpace(name) == "" {
				problem.Set(locales.OnboardingNameRequired())
				return
			}
			deps.Settings.FinishOnboarding(name)
			deps.Feedback.Success(locales.OnboardingWelcome(), name)
		}

		components.Dialog(open, func() {
			ui.Column().Style(s.Width(440), s.Gap(16)).Children(func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Text(locales.OnboardingTitle()).Style(
						s.FontSize(design.FontHero), s.FontWeight(600), s.TextColor(palette.OnSurface),
					)
					ui.Text(locales.OnboardingHint()).Style(
						s.FontSize(design.FontBody), s.TextColor(palette.OnSurfaceVariant),
						s.LineHeight(design.BodyLineHeight),
					)
				})

				components.Field(locales.FieldDisplayName(), func() {
					input := ui.TextInput(displayName).
						MaxLength(24).
						Placeholder(locales.OnboardingNamePlaceholder())
					input.OnSubmit(finish)
					input.Label(locales.FieldDisplayName()).
						Key("onboarding-name").
						AutoFocus()
				}, "")

				ui.Show(func() bool { return problem.Get() != "" }, func() {
					ui.Text(func() string { return problem.Get() }).Style(
						s.FontSize(design.FontCaption), s.TextColor(palette.Error),
					)
				})

				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					components.TextButton("onboarding-skip", locales.OnboardingSkip(), func() {
						deps.Settings.SkipOnboarding()
					})
					ui.Spacer()
					components.FilledButton("onboarding-start", locales.OnboardingStart(), nil, finish)
				})
			})
		})
	})
}
