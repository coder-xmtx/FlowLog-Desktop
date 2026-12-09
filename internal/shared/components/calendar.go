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

// MonthCalendar 是通用的月历组件。
// 它不依赖任何业务包或 App 状态，完全由外部注入数据和回调。
func MonthCalendar(
	calMonth *ui.Signal[time.Time],
	today string,
	hasEntry func(date string) bool,
	onDayClick func(date string),
) ui.Element {
	return ui.Column().Children(func() {

		ui.Dynamic(func() {
			p := design.PaletteOf()
			first := calMonth.Get()
			year, month := first.Year(), first.Month()

			ui.Column().Style(s.Padding(4, 6, 6), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					IconButton("cal-prev", locales.DatePrevMonth(), icon.Left, func() {
						calMonth.Set(first.AddDate(0, -1, 0))
					})

					title := ui.Text(utils.MonthTitle(year, month)).Style(
						s.FontSize(design.FontCaption), s.FontWeight(600), s.TextColor(p.OnSurface),
						s.Grow(1), s.TextAlign(s.Center), s.Cursor(s.CursorPointer),
					)
					title.Tooltip(locales.DateBackToThisMonth()).Label(locales.DateBackToThisMonth())
					title.OnClick(func() {
						now := time.Now()
						calMonth.Set(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local))
					})

					IconButton("cal-next", locales.DateNextMonth(), icon.Right, func() {
						calMonth.Set(first.AddDate(0, 1, 0))
					})
				})

				ui.Row().Children(func() {
					for i := 0; i < 7; i++ {
						w := utils.WeekdayHead(time.Date(2024, 1, 1+i, 0, 0, 0, 0, time.Local))
						ui.Box().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
							ui.Text(w).Style(s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant))
						})
					}
				})

				calendarGrid(first, int(month), today, hasEntry, onDayClick)
			})
		})
	})
}

func calendarGrid(first time.Time, month int, today string, hasEntry func(string) bool, onDayClick func(string)) {
	offset := (int(first.Weekday()) + 6) % 7
	days := time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
	rows := (offset + days + 6) / 7

	grid := ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Gap(2))
	grid.Children(func() {
		for i := 0; i < rows*7; i++ {
			day := i - offset + 1
			if day < 1 || day > days {
				ui.Box().Style(s.Height(28))
				continue
			}
			dayPill(first.Year(), month, day, today, hasEntry, onDayClick)
		}
	})
}

func dayPill(year, month, day int, today string, hasEntry func(string) bool, onDayClick func(string)) {
	p := design.PaletteOf()
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local).Format(utils.DateLayout)
	has := func() bool { return hasEntry(date) }
	isToday := func() bool { return date == today }

	fg := func() s.Color {
		if has() {
			return p.OnPrimaryContainer
		}
		return p.OnSurfaceVariant
	}
	label := func() string {
		text := utils.DayLabel(year, time.Month(month), day)
		if has() {
			text += locales.StudyHasEntries()
		}
		return text
	}

	box := ui.Box().Key("cal-"+date).Style(
		s.Height(28),
		s.Radius(14),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			if has() {
				return s.Of(
					s.Background(p.PrimaryContainer),
					s.Hover(s.Background(p.PrimaryContainer.Mix(p.Primary, 0.10))),
				)
			}
			return s.Of(
				s.Background(s.Transparent),
				s.Hover(s.Background(p.Primary.Alpha(0.10))),
			)
		}),
		s.Dynamic(func() s.Attr {
			if !isToday() {
				return s.Attr{}
			}
			ring := p.Primary
			if has() {
				ring = p.OnPrimaryContainer
			}
			return s.Of(s.BorderWidth(1.5), s.BorderColor(ring))
		}),
	).Label(label).Tooltip(label)

	box.Children(func() {
		ui.Text(strconv.Itoa(day)).Style(
			s.FontSize(design.FontCaption),
			s.TextColor(fg),
			s.Dynamic(func() s.Attr {
				if has() {
					return s.FontWeight(600)
				}
				return s.Attr{}
			}),
		)
	})

	box.OnClick(func() {
		if onDayClick != nil {
			onDayClick(date)
		}
	})
}
