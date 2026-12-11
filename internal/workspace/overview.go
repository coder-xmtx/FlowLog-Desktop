package workspace

import (
	"strings"

	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// quotes 是概览页每天轮换的寄语，按“一年中的第几天”取，同一天固定。
//
// 存函数而不是字符串：初始化时求值会把当时的语言冻住，存函数则每次都
// 按当前语言取，切换语言后重建界面就能换过来。
var quotes = []func() string{
	locales.QuoteTurnIntoOne,
	locales.QuoteProgressPersistence,
	locales.QuoteNotUnderstood,
	locales.QuoteReviewNotReread,
	locales.QuoteMostValuableTen,
	locales.QuoteExplainToOther,
	locales.QuotePatchYesterday,
	locales.QuoteSlowOkay,
	locales.QuoteTrulyLearn,
	locales.QuoteHardestSubject,
	locales.QuoteWhereStuck,
	locales.QuoteTodayNotes,
	locales.QuoteCanSolve,
	locales.QuoteInputOutput,
	locales.QuoteSliceGoal,
	locales.QuoteConfusionStart,
	locales.QuoteMemoryRepetition,
	locales.QuoteTodayHappened,
	locales.QuotePlanPerfect,
	locales.QuoteLearningCompound,
}

// quoteOf 返回某一天的寄语。
//
// 参数 date 是 "2006-01-02" 形式的日期。
func quoteOf(date string) string {
	moment := utils.MustDate(date)
	if moment.IsZero() || len(quotes) == 0 {
		return quotes[0]()
	}
	return quotes[utils.DayNumber(moment)%len(quotes)]()
}

// greetingByHour 按小时返回问候语。
//
// 参数 hour 是 0–23 的小时数。
func greetingByHour(hour int) string {
	switch {
	case hour < 5:
		return locales.GreetingLateNight()
	case hour < 9:
		return locales.GreetingMorning()
	case hour < 11:
		return locales.GreetingForenoon()
	case hour < 13:
		return locales.GreetingNoon()
	case hour < 18:
		return locales.GreetingAfternoon()
	case hour < 23:
		return locales.GreetingEvening()
	}
	return locales.GreetingLateNight()
}

// overview 是记录模式的概览页：问候、每日一图、统计、今天学了什么、待办提醒。
//
// 参数 deps 提供各服务，page 用来跳转到学记或待办页。
func overview(deps Deps, page *ui.Signal[RecordsPage]) ui.Element {
	palette := design.PaletteOf()

	return ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		// 页头：问候语与日期。
		ui.Column().Style(s.Padding(26, 32, 6), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				greeting := greetingByHour(deps.Clock.Now.Get().Hour())
				if name := strings.TrimSpace(deps.Settings.Settings().Get().DisplayName); name != "" {
					return greeting + lang.Separator() + name
				}
				return greeting
			}).Style(
				s.FontSize(design.FontDisplay), s.FontWeight(600), s.LetterSpacing(-0.6),
				s.SingleLine(true), s.TextColor(palette.OnSurface),
			)
			ui.Text(func() string {
				today := deps.Clock.Today.Get()
				return utils.DisplayDateFull(today) + " · " + utils.Weekday(utils.MustDate(today))
			}).Style(
				s.FontSize(design.FontBody), s.TextColor(palette.OnSurfaceVariant),
				s.SingleLine(true),
			)
		})

		ui.ScrollView().Scrollbars(false).Style(
			s.Grow(1), s.Padding(6, 32, 28), s.Gap(18),
		).Children(func() {
			wallpaperHero(deps)
			overviewStats(deps)

			ui.Row().Style(s.Gap(16), s.Align(s.Stretch)).Children(func() {
				ui.Column().Style(s.Grow(1.25), s.MinWidth(0)).Children(func() {
					todayLearning(deps, page)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					dueTodos(deps, page)
				})
			})
		})
	})
}

// wallpaperHero 是概览页顶部的每日一图卡片。
//
// 图片还没到、或者取不到时退回主题渐变；右下角是下载今日图片的按钮。
// 参数 deps 提供每日一图服务与设置（界面语言决定版权文案的语种）。
func wallpaperHero(deps Deps) ui.Element {
	palette := design.PaletteOf()

	hero := ui.Box().Style(
		s.Height(236), s.Radius(design.RadiusLG), s.Overflow(s.Clip),
		s.Background(palette.PrimaryContainer),
	)

	hero.Children(func() {
		ui.Dynamic(func() {
			bitmap := deps.Wallpaper.Background().Get()
			if bitmap == nil {
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
					ui.GradientFill(ui.LinearGradient{
						From: palette.PrimaryContainer, To: palette.SurfaceContainerHigh, Angle: 155,
					}),
				)
				return
			}
			ui.Image(bitmap).Fit(ui.Cover).Style(
				s.Position(s.Absolute),
				s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			)
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				ui.GradientFill(ui.LinearGradient{
					From: s.RGBA(4, 8, 30, 0.10), To: s.RGBA(4, 8, 30, 0.74), Angle: 178,
				}),
			)
		})

		// 文案压在图片上时用浅色，没有图片时用主题文字色。
		onImage := func() bool { return deps.Wallpaper.Background().Get() != nil }
		labelColor := func() s.Color {
			if onImage() {
				return s.RGBA(255, 255, 255, 0.84)
			}
			return palette.OnSurfaceVariant
		}
		quoteColor := func() s.Color {
			if onImage() {
				return s.RGBA(255, 255, 255, 0.98)
			}
			return palette.OnSurface
		}
		creditColor := func() s.Color {
			if onImage() {
				return s.RGBA(255, 255, 255, 0.72)
			}
			return palette.OnSurfaceVariant
		}

		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Justify(s.End), s.Gap(10),
			// 左 28 让文案贴住卡片，右 120 给右下角的下载按钮留出位置。
			s.Padding(26, 120, 26, 28),
		).Children(func() {
			components.IconTextDynamic(icon.Sparkle, locales.OverviewDailyLabel,
				func() float32 { return design.FontCaption }, labelColor)
			ui.Text(func() string { return quoteOf(deps.Clock.Today.Get()) }).Style(
				s.FontSize(design.FontHero), s.FontWeight(600), s.LineHeight(1.4),
				s.TextColor(quoteColor), s.MaxWidth(680),
			)
			ui.Text(func() string {
				image := deps.Wallpaper.Image().Get()
				credit := deps.Wallpaper.Credit(string(deps.Settings.Settings().Get().Language))
				if image.Date == "" && deps.Wallpaper.Loading().Get() {
					return locales.WallpaperLoading()
				}
				if credit == "" {
					return locales.WallpaperCreditPlain()
				}
				return locales.WallpaperCredit(credit)
			}).Style(
				s.FontSize(design.FontTiny), s.TextColor(creditColor),
				s.SingleLine(true), s.MaxWidth(680),
			)
		})

		// 右下角：下载今日图片。只在真的有图时出现。
		ui.Dynamic(func() {
			if deps.Wallpaper.Background().Get() == nil {
				return
			}
			c := design.PaletteOf()
			button := ui.ButtonBase().Key("wallpaper-download").
				Label(locales.WallpaperDownload()).
				Tooltip(locales.WallpaperDownload()).
				Style(
					s.Position(s.Absolute), s.Right(14), s.Bottom(14),
					s.Width(36), s.Height(36), s.Radius(18),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					s.Background(s.RGBA(255, 255, 255, 0.16)),
					s.Hover(s.Background(s.RGBA(255, 255, 255, 0.28))),
					s.Pressed(s.Background(s.RGBA(255, 255, 255, 0.34))),
				)
			button.Children(func() {
				ui.Icon(icon.Download).Style(
					s.Width(17), s.Height(17), s.TextColor(s.RGBA(255, 255, 255, 0.95)),
				)
			})
			button.OnClick(deps.Wallpaper.Download)
			_ = c
		})
	})

	return hero
}

// overviewStats 是概览页的三张统计卡：连续记录、累计记录、今日要点。
//
// 参数 deps 提供学记服务，数字都从它的统计里来。
func overviewStats(deps Deps) ui.Element {
	return ui.Row().Style(s.Gap(14)).Children(func() {
		statCard(icon.Sparkle, locales.OverviewStreak(), func() string {
			return locales.OverviewDaysValue(deps.Studylog.Stats().Streak)
		})
		statCard(icon.Book, locales.OverviewTotalDays(), func() string {
			return locales.OverviewDaysValue(deps.Studylog.Stats().Days)
		})
		statCard(icon.CheckCircle, locales.OverviewTodayPoints(), func() string {
			return locales.OverviewPointsValue(deps.Studylog.DayOf(deps.Clock.Today.Get()).PointCount())
		})
	})
}

// statCard 是一张统计卡：圆角图标、标签与大号数字。
//
// 参数 svg 是图标，label 是标签，value 返回当前数字文本。
func statCard(svg *ui.SVG, label string, value func() string) ui.Element {
	palette := design.PaletteOf()
	return ui.Column().Style(
		s.Grow(1), s.Padding(18), s.Gap(12), s.Radius(design.RadiusMD),
		s.Background(design.CardSurface()), design.CardShadow(),
	).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(34), s.Height(34), s.Radius(17), s.Background(palette.PrimaryContainer),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(svg).Style(
					s.Width(18), s.Height(18), s.TextColor(palette.OnPrimaryContainer),
				)
			})
			ui.Text(label).Style(
				s.FontSize(design.FontCaption), s.FontWeight(500),
				s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true),
			)
		})
		ui.Text(value).Style(
			s.FontSize(design.FontHero), s.FontWeight(600),
			s.TextColor(palette.OnSurface), s.SingleLine(true), s.FontFeatures("lnum"),
		)
	})
}

// todayLearning 是“今天学了什么”卡片：今天记录的前三条与“查看全部”。
//
// 参数 deps 提供学记服务，page 用来跳到学记页。
func todayLearning(deps Deps, page *ui.Signal[RecordsPage]) ui.Element {
	palette := design.PaletteOf()
	const maxShown = 3

	return components.SectionCard(locales.OverviewTodayLearning(), "", func() {
		ui.Dynamic(func() {
			today := deps.Clock.Today.Get()
			entries := deps.Studylog.DayOf(today).Entries
			if len(entries) == 0 {
				components.EmptyState(icon.Book, locales.OverviewNoEntriesToday(),
					locales.OverviewNoEntriesHint(), locales.OverviewWriteToday(), func() {
						deps.Studylog.OpenEditor(today, "")
						page.Set(RecordsStudy)
					})
				return
			}

			ui.Column().Style(s.Gap(12)).Children(func() {
				for index, entry := range entries {
					if index == maxShown {
						break
					}
					ui.Column().Style(s.Gap(5)).Children(func() {
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							components.Chip(entry.Subject, components.TonePrimary)
							if topic := entry.TopicLine(); topic != "" {
								ui.Text(topic).Style(
									s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
									s.SingleLine(true), s.Grow(1),
								)
							}
						})
						summary := ""
						if len(entry.Points) > 0 {
							summary = entry.Points[0].Text
						} else if strings.TrimSpace(entry.Note) != "" {
							summary = utils.FirstLine(entry.Note)
						}
						if summary != "" {
							ui.Text(summary).Style(
								s.FontSize(design.FontBody), s.TextColor(palette.OnSurfaceVariant),
								s.SingleLine(true),
							)
						}
					})
				}
				if extra := len(entries) - maxShown; extra > 0 {
					ui.Text(locales.OverviewMoreEntries(extra)).Style(
						s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
					)
				}
			})

			ui.Row().Children(func() {
				components.TextButton("overview-view-study", locales.OverviewViewAllStudy(), func() {
					page.Set(RecordsStudy)
				})
			})
		})
	})
}

// dueTodos 是“待办提醒”卡片：近两天到期的待办（含已过期）。
//
// 参数 deps 提供待办服务，page 用来跳到待办页。
func dueTodos(deps Deps, page *ui.Signal[RecordsPage]) ui.Element {
	palette := design.PaletteOf()

	return components.SectionCard(locales.OverviewTodoReminders(), "", func() {
		ui.Dynamic(func() {
			today := deps.Clock.Today.Get()
			due := deps.Todo.DueSoon(today)
			if len(due) == 0 {
				ui.Text(locales.OverviewNoDueSoon()).Style(
					s.FontSize(design.FontBody), s.TextColor(palette.OnSurfaceVariant),
				)
				ui.Row().Children(func() {
					components.TonalButton("overview-view-todos", locales.OverviewViewTodos(), nil, func() {
						page.Set(RecordsTodo)
					})
				})
				return
			}

			ui.Column().Style(s.Gap(2)).Children(func() {
				for index, item := range due {
					if index == 4 {
						break
					}
					overviewTodoRow(deps, item, today)
				}
			})
			if extra := len(due) - 4; extra > 0 {
				ui.Text(locales.OverviewMoreTodos(extra)).Style(
					s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
				)
			}
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(locales.OverviewPending(len(due))).Style(
					s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant),
				)
				ui.Spacer()
				components.TextButton("overview-all-todos", locales.CommonViewAll(), func() {
					page.Set(RecordsTodo)
				})
			})
		})
	})
}

// overviewTodoRow 是待办提醒里的一行：勾选框、标题与截止状态。
//
// 参数 deps 提供待办服务，item 是要显示的一条待办，today 是今天。
func overviewTodoRow(deps Deps, item todo.Todo, today string) {
	palette := design.PaletteOf()
	id := item.ID

	row := ui.Row().Key("overview-todo-"+id).Style(
		s.Gap(10), s.Align(s.Center), s.Padding(4, 6), s.Radius(design.RadiusXS),
		design.HoverLayer(palette.OnSurface),
	)
	row.Children(func() {
		done := ui.NewSignal(item.Done)
		ui.Watch(done.Get, func(value bool, _ bool) {
			if current, ok := deps.Todo.ByID(id); ok && current.Done != value {
				deps.Todo.Toggle(id, value)
			}
		})
		components.Checkbox("overview-cb-"+id, done, item.Title)

		color := func() s.Color {
			if done.Get() {
				return palette.OnSurfaceVariant
			}
			return palette.OnSurface
		}
		ui.Text(item.Title).Style(
			s.FontSize(design.FontBody), s.Grow(1), s.SingleLine(true), s.TextColor(color),
			s.Dynamic(func() s.Attr {
				if done.Get() {
					return s.Strikethrough(true)
				}
				return s.Attr{}
			}),
		)

		if item.Priority != todo.PriorityNone {
			components.ChipWithIcon(icon.Flag, priorityLabel(item.Priority), priorityTone(item.Priority))
		}
		tone := components.ToneNeutral
		switch item.DueStateOf(today) {
		case todo.DueOverdue:
			tone = components.ToneError
		case todo.DueToday:
			tone = components.TonePrimary
		}
		components.Chip(todoDueLabel(item, today), tone)
	})
}

// priorityLabel 返回重要级在界面上的短文案。
//
// 参数 priority 是待办的重要级。
func priorityLabel(priority todo.Priority) string {
	switch priority {
	case todo.PriorityHigh:
		return locales.TodoPriorityHigh()
	case todo.PriorityMedium:
		return locales.TodoPriorityMedium()
	case todo.PriorityLow:
		return locales.TodoPriorityLow()
	}
	return locales.TodoPriorityNone()
}

// priorityTone 返回重要级对应的芯片语气。
//
// 参数 priority 是待办的重要级：高为错误色、中为提醒色、低为辅助色。
func priorityTone(priority todo.Priority) components.Tone {
	switch priority {
	case todo.PriorityHigh:
		return components.ToneError
	case todo.PriorityMedium:
		return components.ToneWarning
	case todo.PriorityLow:
		return components.ToneSecondary
	}
	return components.ToneNeutral
}

// todoDueLabel 返回一条待办在界面上的截止文案。
//
// 参数 item 是待办，today 是今天的日期字符串；没有截止日期时返回空字符串。
func todoDueLabel(item todo.Todo, today string) string {
	switch item.DueStateOf(today) {
	case todo.DueOverdue:
		return locales.TodoOverdueWith(utils.DisplayDate(item.DueOn))
	case todo.DueToday:
		return locales.TodoDueToday()
	case todo.DueTomorrow:
		return locales.TodoDueTomorrow()
	case todo.DueLater:
		return locales.TodoDueOn(utils.DisplayDate(item.DueOn))
	}
	return ""
}
