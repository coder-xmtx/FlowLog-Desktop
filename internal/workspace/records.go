package workspace

import (
	"time"

	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/features/studylog"
	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// recordsMode 是记录模式：左侧导航加右侧页面（概览 / 学记 / 随笔 / 待办）。
//
// 参数 deps 提供各服务，page 是当前二级页面。
func recordsMode(deps Deps, page *ui.Signal[RecordsPage]) ui.Element {
	return ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
		recordsSidebar(deps, page)
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Dynamic(func() {
				switch page.Get() {
				case RecordsStudy:
					studylog.Page(deps.Studylog)
				case RecordsJournal:
					journal.Page(deps.Journal)
				case RecordsTodo:
					todo.Page(deps.Todo)
				default:
					overview(deps, page)
				}
			})
		})
	})
}

// recordsSidebar 是记录模式的侧边栏：三个导航项、月历与版本号。
//
// 参数 deps 提供各服务，page 是当前二级页面，点导航项切换它。
func recordsSidebar(deps Deps, page *ui.Signal[RecordsPage]) ui.Element {
	palette := design.PaletteOf()
	now := time.Now()
	monthCursor := ui.NewSignal(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local))

	sidebar := ui.Column().Style(
		s.Width(design.SidebarWidthRecords), s.NoShrink(true), s.Height(s.Fill),
		s.Background(palette.SurfaceContainerLow), s.Gap(4), s.Padding(10),
	)

	sidebar.Children(func() {
		ui.Dynamic(func() {
			current := page.Get()
			components.NavItem(components.NavItemProps{
				Key: "nav-study", Icon: icon.Book, Label: locales.NavStudy(),
				Badge: len(deps.Studylog.DayOf(deps.Clock.Today.Get()).Entries), Active: current == RecordsStudy,
				OnClick: func() { page.Set(RecordsStudy) },
			})
			components.NavItem(components.NavItemProps{
				Key: "nav-journal", Icon: icon.Journal, Label: locales.NavJournal(),
				Badge: deps.Journal.TodayCount(), Active: current == RecordsJournal,
				OnClick: func() { page.Set(RecordsJournal) },
			})
			done, total := deps.Todo.Progress()
			components.NavItem(components.NavItemProps{
				Key: "nav-todo", Icon: icon.Todo, Label: locales.NavTodo(),
				Badge: total - done, Active: current == RecordsTodo,
				OnClick: func() { page.Set(RecordsTodo); deps.Todo.FocusInput().Set(true) },
			})
		})

		ui.Spacer()

		// 月历：有记录的日子标出来，点一天跳到学记页。
		ui.Dynamic(func() {
			today := deps.Clock.Today.Get()
			components.MonthCalendar(
				monthCursor,
				today,
				func(date string) bool { return deps.Studylog.CalendarMark(date) },
				func(date string) {
					page.Set(RecordsStudy)
					deps.Studylog.ClearFilters()
					deps.Studylog.RevealDate().Set(date)
				},
			)
		})

		ui.Text("v"+deps.SettingsEnv.AppVersion()).Style(
			s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
			s.Padding(4, 8, 2), s.NoShrink(true),
		)
	})

	return sidebar
}
