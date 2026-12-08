package view

import (
	"strconv"
	"time"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MonthCalendar 是侧边栏里的月历：有记录的日子填主色容器色，今天描边。
//
// 点某一天会跳到学记页并滚到那一天，这是「翻旧账」最顺手的入口。
func MonthCalendar(a *app.App) {
	ui.Dynamic(func() {
		p := design.PaletteOf()
		first := a.CalMonth.Get()
		year, month := first.Year(), first.Month()

		ui.Column().Style(s.Padding(4, 6, 6), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
				components.IconButton("cal-prev", locales.DatePrevMonth(), icon.Left, func() {
					a.CalMonth.Set(first.AddDate(0, -1, 0))
				})

				title := ui.Text(utils.MonthTitle(year, month)).Style(
					s.FontSize(design.FontCaption), s.FontWeight(600), s.TextColor(p.OnSurface),
					s.Grow(1), s.TextAlign(s.Center), s.Cursor(s.CursorPointer),
				)
				title.Tooltip(locales.DateBackToThisMonth()).Label(locales.DateBackToThisMonth())
				title.OnClick(func() {
					now := time.Now()
					a.CalMonth.Set(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local))
				})

				components.IconButton("cal-next", locales.DateNextMonth(), icon.Right, func() {
					a.CalMonth.Set(first.AddDate(0, 1, 0))
				})
			})

			// 星期表头，从周一开始
			ui.Row().Children(func() {
				for i := 0; i < 7; i++ {
					w := utils.WeekdayHead(time.Date(2024, 1, 1+i, 0, 0, 0, 0, time.Local))
					ui.Box().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
						ui.Text(w).Style(s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant))
					})
				}
			})

			calendarGrid(a, first, int(month))
		})
	})
}

// calendarGrid 画日期格子：先是月初的空格，再是 1..n。
func calendarGrid(a *app.App, first time.Time, month int) {
	// 周一为一周的第一天：Go 的 Sunday=0，换算成 Monday=0。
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
			dayPill(a, first.Year(), month, day)
		}
	})
}

// dayPill 是月历里的一格。
func dayPill(a *app.App, year, month, day int) {
	p := design.PaletteOf()
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local).
		Format(utils.DateLayout)
	has := func() bool { return a.HasEntries(date) }
	today := func() bool { return date == a.Today.Get() }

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
		// 底色与悬停色都随「这一天有没有记录」变，所以整组放进 Dynamic：
		// 状态属性本身只能取常量。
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
			if !today() {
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
		a.RevealDate.Set(date)
		a.Router.Push("/study")
	})
}
