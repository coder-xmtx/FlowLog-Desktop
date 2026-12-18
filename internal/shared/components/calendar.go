package components

import (
	"strconv"
	"time"

	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MonthCalendar 是通用的月历组件，不依赖任何业务包或应用状态。
//
// 参数 calMonth 是当前显示的月份（当月 1 号，读写都由调用方持有），
// today 是今天的日期字符串（"2006-01-02"），hasEntry 报告某天有没有记录，
// onDayClick 是点击某一天的回调。
func MonthCalendar(
	calMonth *ui.Signal[time.Time],
	today string,
	hasEntry func(date string) bool,
	onDayClick func(date string),
) ui.Element {
	return ui.Column().Children(func() {
		ui.Dynamic(func() {
			palette := design.PaletteOf()
			first := calMonth.Get()
			year, month := first.Year(), first.Month()

			ui.Column().Style(s.Padding(4, 6, 6), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					IconButton("cal-prev", locales.DatePrevMonth(), icon.Left, func() {
						calMonth.Set(first.AddDate(0, -1, 0))
					})

					title := ui.Text(utils.MonthTitle(year, month)).Style(
						s.FontSize(design.FontCaption), s.FontWeight(600),
						s.TextColor(palette.OnSurface), s.Grow(1),
						s.TextAlign(s.Center), s.Cursor(s.CursorPointer),
					)
					title.Label(locales.DateBackToThisMonth())
					title.Tooltip(locales.DateBackToThisMonth())
					title.OnClick(func() {
						now := time.Now()
						calMonth.Set(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local))
					})

					IconButton("cal-next", locales.DateNextMonth(), icon.Right, func() {
						calMonth.Set(first.AddDate(0, 1, 0))
					})
				})

				ui.Row().Children(func() {
					// 表头从周日开始，与下面日期格的 offset（time.Weekday 的 0 是周日）一致。
					for dayIndex := 0; dayIndex < 7; dayIndex++ {
						weekdayName := utils.WeekdayHead(time.Date(2024, 1, 7+dayIndex, 0, 0, 0, 0, time.Local))
						ui.Box().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
							ui.Text(weekdayName).Style(
								s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
							)
						})
					}
				})

				calendarGrid(first, int(month), today, hasEntry, onDayClick)
			})
		})
	})
}

// calendarGrid 画一个月的日期格：7 列，从周日开始。
//
// 参数 first 是当月 1 号，month 是月份数字，today 是今天，其余同 MonthCalendar。
func calendarGrid(first time.Time, month int, today string, hasEntry func(string) bool, onDayClick func(string)) {
	offset := int(first.Weekday())
	daysInMonth := time.Date(first.Year(), time.Month(month)+1, 0, 0, 0, 0, 0, time.Local).Day()
	rows := (offset + daysInMonth + 6) / 7

	grid := ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Gap(2))
	grid.Children(func() {
		for cell := 0; cell < rows*7; cell++ {
			dayNumber := cell - offset + 1
			if dayNumber < 1 || dayNumber > daysInMonth {
				ui.Box().Style(s.Height(30))
				continue
			}
			dayPill(first.Year(), month, dayNumber, today, hasEntry, onDayClick)
		}
	})
}

// dayPill 画月历里的一天：今天带描边，有记录的日子用主色容器底。
//
// 参数 year 与 month 是所属年月，dayNumber 是几号，其余同 MonthCalendar。
func dayPill(year, month, dayNumber int, today string, hasEntry func(string) bool, onDayClick func(string)) {
	palette := design.PaletteOf()
	date := time.Date(year, time.Month(month), dayNumber, 0, 0, 0, 0, time.Local).Format(utils.DateLayout)
	has := func() bool { return hasEntry(date) }
	isToday := date == today

	foreground := func() s.Color {
		if has() {
			return palette.OnPrimaryContainer
		}
		return palette.OnSurfaceVariant
	}
	label := func() string {
		text := utils.DayLabel(year, time.Month(month), dayNumber)
		if has() {
			text += locales.StudyHasEntries()
		}
		return text
	}

	cell := ui.Box().Key("cal-"+date).Style(
		s.Height(30), s.Radius(15),
		s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			if has() {
				return s.Of(
					s.Background(palette.PrimaryContainer),
					s.Hover(s.Background(palette.PrimaryContainer.Mix(palette.Primary, 0.10))),
				)
			}
			return s.Of(
				s.Background(s.Transparent),
				s.Hover(s.Background(palette.Primary.Alpha(0.10))),
			)
		}),
		s.Dynamic(func() s.Attr {
			if !isToday {
				return s.Attr{}
			}
			ring := palette.Primary
			if has() {
				ring = palette.OnPrimaryContainer
			}
			return s.Of(s.BorderWidth(1.5), s.BorderColor(ring))
		}),
	).Label(label()).Tooltip(label())

	cell.Children(func() {
		ui.Text(strconv.Itoa(dayNumber)).Style(
			s.FontSize(design.FontCaption),
			s.TextColor(foreground),
			s.Dynamic(func() s.Attr {
				if has() {
					return s.FontWeight(600)
				}
				return s.Attr{}
			}),
		)
	})

	cell.OnClick(func() {
		if onDayClick != nil {
			onDayClick(date)
		}
	})
}
