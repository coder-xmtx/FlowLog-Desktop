package todo

import (
	"time"

	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// duePicker 在输入行里画出「截止日期」按钮与它的弹层。
//
// 参数 service 是待办服务；参数 open 是弹层的打开信号，由页面持有并在每次
// 打开时复用——Popover 的内容只在打开期间存在，打开信号必须放在外面。
// 弹层左边是快捷选项，右边是月历：翻月只移动日历游标，点具体某一天才通过
// SetDue 选定日期并关闭。
func duePicker(service *Service, open *ui.Signal[bool]) {
	palette := design.PaletteOf()

	label := func() string {
		dueOn := service.DueOn().Get()
		if dueOn == "" {
			return locales.FieldDueDate()
		}
		return locales.TodoDueOn(utils.DisplayDate(dueOn))
	}

	// 打开弹层时把日历对到已选日期所在的月份；还没选过就回到本月。
	anchor := components.OutlinedButton("todo-due", label, icon.Calendar, func() {
		open.Set(!open.Peek())
		if !open.Peek() {
			return
		}
		service.DueCalendar().Set(monthStart(service))
	})
	anchor.Tooltip(locales.TodoDuePicker())

	// choose 选定截止日期并关闭弹层，然后把焦点送回输入框。
	choose := func(date string) {
		service.SetDue(date)
		open.Set(false)
		service.FocusInput().Set(true)
	}

	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(
			s.Padding(10), s.Gap(14), s.Radius(design.RadiusMD),
			s.Background(palette.SurfaceContainerHigh), design.CardShadow(),
		)
		ui.Row().Style(s.Gap(14), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Width(132), s.Gap(4)).Children(func() {
				ui.Text(locales.FieldDueDate()).Style(
					s.FontSize(design.FontCaption), s.FontWeight(600),
					s.TextColor(palette.OnSurfaceVariant), s.Padding(0, 10, 4),
				)
				today := currentDay(service)
				components.MenuButton("due-today", locales.DateToday(), func() {
					choose(today.Format(utils.DateLayout))
				})
				components.MenuButton("due-tomorrow", locales.DateTomorrow(), func() {
					choose(today.AddDate(0, 0, 1).Format(utils.DateLayout))
				})
				components.MenuButton("due-weekend", locales.DateThisWeekend(), func() {
					choose(weekendDay(today).Format(utils.DateLayout))
				})
				components.Divider()
				components.MenuButton("due-clear", locales.TodoDueClear(), func() {
					choose("")
				})
			})

			calendar := ui.Calendar(service.DueCalendar()).Browse()
			calendar.Key("due-calendar").Label(locales.FieldDueDate())
			calendar.OnChoose(func(day time.Time) {
				choose(day.Format(utils.DateLayout))
			})
		})
	})
}

// currentDay 返回待办时钟里的今天；解析失败时退回系统当前日期。
//
// 参数 service 是待办服务。这里用 Peek 而不是 Today()：它可能在弹层的构建
// 函数里调用，那里不应建立对时钟信号的订阅。
func currentDay(service *Service) time.Time {
	if today := utils.MustDate(service.clk.Today.Peek()); !today.IsZero() {
		return today
	}
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
}

// monthStart 返回当前应显示的日历月份（当月 1 号）：有截止日期时用它的月份。
//
// 参数 service 是待办服务。
func monthStart(service *Service) time.Time {
	day := currentDay(service)
	if dueOn := utils.MustDate(service.DueOn().Peek()); !dueOn.IsZero() {
		day = dueOn
	}
	return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.Local)
}

// weekendDay 返回本周末（周日）的日期；今天已经是周日时返回今天。
//
// 参数 today 是今天的日期。
func weekendDay(today time.Time) time.Time {
	offset := (7 - int(today.Weekday())) % 7
	return today.AddDate(0, 0, offset)
}
