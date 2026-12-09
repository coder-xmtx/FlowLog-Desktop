// Package pages 是流记的四个页面：首页、学记、待办、设置。
//
// 每个页面都是「状态 → 元素树」的函数：窗口打开时运行一次，之后由信号
// 驱动。页面只读状态、调动作，不直接碰数据库。
package pages

import (
	"strconv"
	"strings"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/features/studylog"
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

// quotes 是首页每天轮换的寄语，按「一年中的第几天」取，同一天固定。
//
// 存函数而不是字符串：初始化时求值会把当时的语言冻住，存函数则每次都
// 按当前语言取，切换语言后下一帧就换过来。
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

// QuoteOf 返回某个日期的寄语
func QuoteOf(date string) string {
	t := utils.MustDate(date)
	if t.IsZero() || len(quotes) == 0 {
		return quotes[0]()
	}
	return quotes[utils.DayNumber(t)%len(quotes)]()
}

// greetingByHour 按小时返回问候语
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

// Home 是首页：问候、寄语大图、三张统计卡、今天的记录与待办提醒。
func Home(a *app.App) {
	p := design.PaletteOf()

	ui.Column().Style(
		s.Grow(1),
		s.MinWidth(0),
	).Children(func() {
		ui.Column().Style(
			s.Padding(32, 32, 10),
			s.Gap(2),
		).Children(func() {
			ui.Text(func() string { return greeting(a) }).Style(
				s.FontSize(design.FontDisplay),
				s.FontWeight(600),
				s.LetterSpacing(-0.6),
				s.SingleLine(true),
				s.TextColor(p.OnSurface),
			)
			ui.Text(func() string {
				today := a.Today.Get()
				return utils.DisplayDateFull(today) + " · " + utils.Weekday(utils.MustDate(today))
			}).Style(
				s.FontSize(design.FontBody),
				s.TextColor(p.OnSurfaceVariant),
				s.SingleLine(true),
			)
		})

		ui.ScrollView().Scrollbars(false).Style(s.Grow(1), s.Padding(6, 32, 28), s.Gap(18)).Children(func() {
			hero(a)

			ui.Row().Style(s.Gap(14)).Children(func() {
				statCard(icon.Sparkle, locales.HomeStreak(), func() string { return statValue(a.Streak(), "天") })
				statCard(icon.Book, locales.HomeTotalDays(), func() string { return statValue(a.DaysWritten(), "天") })
				statCard(icon.CheckCircle, locales.HomePointsToday(), func() string {
					return statValue(a.DayShown(a.Today.Get()).PointCount(), "条")
				})
			})

			ui.Row().Style(s.Gap(16), s.Align(s.Stretch)).Children(func() {
				ui.Column().Style(s.Grow(1.25), s.MinWidth(0)).Children(func() {
					todayLearning(a)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					dueCard(a)
				})
			})
		})
	})
}

// greeting 给问候语加上称呼
func greeting(a *app.App) string {
	g := greetingByHour(a.Now.Get().Hour())
	if name := a.GreetingName(); name != "" {
		return g + lang.Separator() + name
	}
	return g
}

// hero 是首页顶部的大卡片：必应每日一图；图没到或取不到时用品牌渐变兜底。
func hero(a *app.App) {
	p := design.PaletteOf()
	box := ui.Box().Style(
		s.Height(220),
		s.Radius(design.RadiusLG),
		s.Overflow(s.Clip),
	)

	box.Children(func() {
		ui.Show(func() bool { return a.BG.Get() != nil }, func() {
			// 绝对定位 + 负 ZIndex：照片与压暗层垫在正文下面。
			ui.Image(func() ui.ImageSource { return a.BG.Get() }).Fit(ui.Cover).Style(
				s.Position(s.Absolute),
				s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.ZIndex(-3),
			)
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.ZIndex(-2),
				ui.GradientFill(ui.LinearGradient{From: s.Transparent, To: s.RGBA(4, 8, 30, 0.74), Angle: 178}),
			)
			heroContent(a, true)
		}, func() {
			// 没有图片：低饱和的品牌色渐变，比一整块强调色安静得多。
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.ZIndex(-2),
				ui.GradientFill(ui.LinearGradient{From: p.PrimaryContainer, To: p.SurfaceContainerHigh, Angle: 155}),
			)
			heroContent(a, false)
		})
	})
}

// heroContent 是卡片上的文字：标签、寄语、图片署名
//
// 参数 onImage 为真时用白色文字（压在照片上），否则用主题文字色。
func heroContent(a *app.App, onImage bool) {
	p := design.PaletteOf()
	labelColor, quoteColor, creditColor := p.OnSurfaceVariant, p.OnSurface, p.OnSurfaceVariant
	if onImage {
		labelColor = s.RGBA(255, 255, 255, 0.82)
		quoteColor = s.RGBA(255, 255, 255, 0.98)
		creditColor = s.RGBA(255, 255, 255, 0.70)
	}
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Justify(s.End), s.Padding(26, 28),
		s.Gap(10),
	).Children(func() {
		ui.Row().Style(
			s.Gap(6),
			s.Align(s.Center),
		).Children(func() {
			ui.Icon(icon.Sparkle).Style(s.FontSize(design.FontSmall), s.TextColor(labelColor))
			ui.Text(locales.HomeDailyQuote()).Style(
				s.FontSize(design.FontCaption),
				s.FontWeight(600),
				s.LetterSpacing(1.2),
				s.TextColor(labelColor),
			)
		})
		ui.Text(func() string { return QuoteOf(a.Today.Get()) }).Style(
			s.FontSize(design.FontHero),
			s.FontWeight(600),
			s.LineHeight(1.4),
			s.TextColor(quoteColor),
			s.MaxWidth(680),
		)
		ui.Show(func() bool { return a.BGCopyright.Get() != "" }, func() {
			ui.Text(func() string { return locales.BgBingDailyImage(a.BGCopyright.Get()) }).Style(
				s.FontSize(design.FontTiny),
				s.TextColor(creditColor),
				s.SingleLine(true),
				s.MaxWidth(680),
			)
		}, func() {
			ui.Show(func() bool { return a.BGLoading.Get() }, func() {
				ui.Text(locales.BgLoadingToday()).Style(
					s.FontSize(design.FontTiny),
					s.TextColor(creditColor),
					s.SingleLine(true),
					s.MaxWidth(680),
				)
			})
		})
	})
}

// statCard 是一张统计卡：圆角图标 + 标签 + 数字。
func statCard(icon *ui.SVG, label string, value func() string) {
	p := design.PaletteOf()
	ui.Column().Style(
		s.Grow(1), s.Padding(18), s.Gap(12), s.Radius(design.RadiusMD),
		s.Background(cardSurface()),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(23, 32, 74, 0.04)}),
	).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(34), s.Height(34), s.Radius(17), s.Background(p.PrimaryContainer),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Icon(icon).Style(s.FontSize(design.FontLead), s.TextColor(p.OnPrimaryContainer))
			})
			ui.Text(label).Style(s.FontSize(design.FontCaption), s.FontWeight(500),
				s.TextColor(p.OnSurfaceVariant), s.SingleLine(true))
		})
		ui.Text(value).Style(s.FontSize(design.FontHero), s.FontWeight(600),
			s.TextColor(p.OnSurface), s.SingleLine(true), s.FontFeatures("lnum"))
	})
}

// todayLearning 首页左栏：今天记下的学习条目。
func todayLearning(a *app.App) ui.Element {
	p := design.PaletteOf()
	const max = 3

	return components.SectionCard(locales.HomeWhatLearned(), "", func() {
		ui.Dynamic(func() {
			today := a.DayShown(a.Today.Get())
			if len(today.Entries) == 0 {
				components.EmptyState(icon.Book, locales.HomeNoEntriesYet(),
					locales.StudyRecordHint(), locales.StudyWriteToday(), func() {
						a.OpenEditor(a.Today.Peek(), "")
					})
				return
			}

			for i, e := range today.Entries {
				if i == max {
					break
				}
				ui.Column().Style(s.Gap(5)).Children(func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						components.Chip(e.Subject, components.TonePrimary)
						if topic := studylog.TopicLine(e); topic != "" {
							ui.Text(topic).Style(s.FontSize(design.FontSmall),
								s.TextColor(p.OnSurfaceVariant), s.SingleLine(true), s.Grow(1))
						}
					})
					summary := ""
					if len(e.Points) > 0 {
						summary = e.Points[0].Text
					} else if strings.TrimSpace(e.Note) != "" {
						summary = utils.FirstLine(e.Note)
					}
					if summary != "" {
						ui.Text(summary).Style(s.FontSize(design.FontBody),
							s.TextColor(p.OnSurfaceVariant), s.SingleLine(true), s.Padding(0, 2))
					}
				})
			}

			if extra := len(today.Entries) - max; extra > 0 {
				ui.Text(locales.StudyMoreEntries(extra)).Style(
					s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
			}
		})

		ui.Row().Children(func() {
			components.TextButton("view-all-study", locales.StudyViewAll(), func() {
				a.Router.Push("/study")
			})
		})
	})
}

// dueCard 首页右栏：今天与明天到期的待办（含已过期的）。
func dueCard(a *app.App) ui.Element {
	p := design.PaletteOf()

	return components.SectionCard(locales.TodoReminders(), "", func() {
		ui.Dynamic(func() {
			today := a.Today.Get()
			due := todo.DueSoon(a.Todos.Get(), today)
			if len(due) == 0 {
				ui.Text(locales.TodoNoDueSoon()).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant))
				ui.Row().Children(func() {
					components.TonalButton("goto-todo", locales.HomeViewTodos(), nil, func() { a.Router.Push("/todo") })
				})
				return
			}

			for i, todo := range due {
				if i == 4 {
					break
				}
				dueRow(a, todo, today)
			}

			if extra := len(due) - 4; extra > 0 {
				ui.Text(locales.TodoMore(extra)).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
			}

			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(locales.TodoPending(len(due))).Style(
					s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
				ui.Spacer()
				components.TextButton("all-todos", locales.TodoAll(), func() { a.Router.Push("/todo") })
			})
		})
	})
}

// dueRow 是一条到期提醒：勾选框、内容、截止状态。
func dueRow(a *app.App, todo_this todo.Todo, today string) {
	p := design.PaletteOf()
	id := todo_this.ID

	row := ui.Row().Key("home-todo-"+id).Style(
		s.Gap(10), s.Align(s.Center), s.Padding(4, 8), s.Radius(design.RadiusXS),
		design.HoverLayer(p.OnSurface),
	)
	row.Children(func() {
		cb := ui.NewSignal(todo_this.Done)
		components.Checkbox("home-cb-"+id, cb, todo_this.Text)
		ui.Watch(cb.Get, func(done bool, _ bool) {
			if i := a.TodoIndex(id); i >= 0 {
				t := a.Todos.Peek()[i]
				if t.Done == done {
					return
				}
				t.Done = done
				a.SaveTodo(t)
			}
		})
		text := todo_this.Text
		if todo_this.Done {
			ui.Text(text).Style(s.FontSize(design.FontBody), s.Grow(1), s.SingleLine(true),
				s.TextColor(p.OnSurfaceVariant), s.Strikethrough(true))
		} else {
			ui.Text(text).Style(s.FontSize(design.FontBody), s.Grow(1), s.SingleLine(true),
				s.TextColor(p.OnSurface))
		}

		state := todo_this.DueStateOf(today)
		tone := components.ToneNeutral
		switch state {
		case todo.DueOverdue:
			tone = components.ToneError
		case todo.DueToday:
			tone = components.TonePrimary
		}
		components.Chip(todo_this.DueLabel(today), tone)
	})
}

// cardSurface 返回卡片的底色：浅色是纯白，深色是高一层容器。
func cardSurface() s.Color {
	return s.LightDark(design.Light().SurfaceContainerLowest, design.Dark().SurfaceContainer)
}

// plural 返回「3 条」这样的数量词。
func plural(n int, unit string) string { return strconv.Itoa(n) + " " + unit }

// statValue 把「数字 + 量词」写成当前语言的写法：中文「3 天」，英文 "3 days"。
//
// 量词只有「天」和「条」（今日要点的条数）两种，英文的单复数在这里写死。
func statValue(n int, unit string) string {
	if lang.IsEnglish() {
		switch unit {
		case "天":
			if n == 1 {
				return "1 day"
			}
			return strconv.Itoa(n) + " days"
		case "条":
			if n == 1 {
				return "1 point"
			}
			return strconv.Itoa(n) + " points"
		}
	}
	return plural(n, unit)
}
