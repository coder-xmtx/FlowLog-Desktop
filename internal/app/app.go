// Package app 是流记的应用状态与动作。
//
// 它管数据：学记、待办、设置，以及所有会改数据的操作（保存、删除、撤销、
// 备份、恢复、检查更新）。它不画界面：页面在 internal/pages，外壳在 internal/view，
// 两者都读这里的信号、调这里的方法。
//
// MyGo 1.0 的视图只运行一次：界面上会变的东西都放在信号里，页面把信号
// 交给元素，元素自己跟着变。所以在包内读状态一律用 Peek（不订阅），
// 改完数据一律 Set 或 Notify，界面才会跟着重画。
package app

import (
	"sort"
	"time"

	"flowlog-desktop/internal/features/journal"
	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/features/studylog"
	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"
	"flowlog-desktop/internal/store"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// always 给切片信号用：内容改了就地改，改完 Notify，所以比较永远算「不同」。
func always[T any](_, _ T) bool { return false }

// App 是窗口里显示的全部状态。
//
// 数据是公开的信号：页面直接读，动作方法负责改。写操作一律走方法，
// 不要在页面里直接给切片追加元素——方法里还要落库、去重、排序。
type App struct {
	// Store 是数据库句柄；Win 用于后台任务回到主线程。
	Store *store.Store
	Win   *mygo.Window
	// Router 管页面路径。
	Router *ui.Router

	// Days 有记录的日子，按日期倒序；今天永远在列表里（哪怕还空着）。
	Days *ui.Signal[[]studylog.Day]
	// Todos 全部待办，独立于学记。
	Todos *ui.Signal[[]todo.Todo]
	// Notes 全部随笔，按日期倒序。
	Notes *ui.Signal[[]journal.Note]
	// Today 是今天的日期字符串，跨零点时由 RollOver 更新。
	Today *ui.Signal[string]
	// Now 是当前时间，每分钟更新一次：问候语、日期都跟着它。
	Now *ui.Signal[time.Time]

	// Settings 是应用设置。
	Settings *ui.Signal[settings.Settings]
	// Maximized 报告窗口是不是最大化，标题栏的按钮跟着它变。
	Maximized *ui.Signal[bool]
	// Dark 表示界面当前是深色：侧边栏的外观按钮跟着它换图标。
	Dark *ui.Signal[bool]
	// LastDark 是上一帧实际用的深浅色，供没有 Context 的切换回调使用。
	LastDark *ui.Signal[bool]

	// ---- 学记页 ----

	// Query 是搜索框里的关键词，空字符串表示不搜索。
	Query *ui.Signal[string]
	// SubjectFilter 是按科目筛选时选中的科目，空字符串表示全部科目。
	SubjectFilter *ui.Signal[string]
	// FocusSearch 置真时学记页把焦点送回搜索框，随后自己复位。
	FocusSearch *ui.Signal[bool]
	// RevealDate 是侧边栏日历点中的日期：列表滚到那一行。
	RevealDate *ui.Signal[string]

	// ---- 待办页 ----

	// TodoDraft 是输入框里的草稿。
	TodoDraft *ui.Signal[string]
	// TodoDue 是新待办的截止日期，零值表示不设。
	TodoDue *ui.Signal[time.Time]
	// CalView 是截止日期弹层里日历的游标。
	CalView *ui.Signal[time.Time]
	// TodoFilter 是 0 全部 / 1 进行中 / 2 已完成。
	TodoFilter *ui.Signal[int]
	// FocusInput 置真时待办页把焦点送回输入框，随后自己复位。
	FocusInput *ui.Signal[bool]

	// CalMonth 是侧边栏月历显示的月份（当月 1 号）。
	CalMonth *ui.Signal[time.Time]

	// ---- 弹层 ----

	// Editor 是「写学记」弹窗的草稿。
	Editor EditorState
	// Confirm 是全局确认框。
	Confirm ConfirmState
	// Onboarding 是首次启动的称呼引导。
	Onboarding OnboardingState
	// DuePicker 表示截止日期弹层是否打开。
	DuePicker *ui.Signal[bool]
	// NoteEditor 是「写随笔」弹窗的草稿。
	NoteEditor NoteEditorState
	// NoteQuery 是随笔页的搜索词。
	NoteQuery *ui.Signal[string]

	// ---- 首页背景（必应每日一图）----

	// BG 是当日背景图，nil 表示还在加载或取不到。
	BG *ui.Signal[*ui.Bitmap]
	// BGCopyright 是图片版权说明。
	BGCopyright *ui.Signal[string]
	// BGDay 是当前背景图所属的日期（2006-01-02）。
	BGDay string
	// BGLoading 表示背景图正在下载。
	BGLoading *ui.Signal[bool]

	// ---- 自动更新 ----

	// Update 是自动更新的状态。
	Update UpdateState
	// ReleaseNotes 是当前版本的发布说明（来自 CHANGELOG.md）。
	ReleaseNotes *ui.Signal[string]

	// BackupSeq 每做一次备份就加一：设置页据此重算备份状态。
	BackupSeq *ui.Signal[int]

	// ToastSeq 每攒下一条提示就加一：界面监听它，把 toasts 取走展示。
	ToastSeq *ui.Signal[int]
	// toasts 是待展示的提示，由界面取走。
	toasts []Toast
}

// EditorState 是「写学记」弹窗的草稿。
type EditorState struct {
	// Open 表示弹窗是否显示。
	Open *ui.Signal[bool]
	// Date 是这条记录所属的日期。
	Date *ui.Signal[time.Time]
	// EntryID 是正在编辑的条目 ID；空字符串表示新增。
	EntryID string
	// Subject、Chapter、Section 是科目与章、节。
	Subject, Chapter, Section *ui.Signal[string]
	// Points 是要点，一行一条。
	Points *ui.Signal[string]
	// Note 是备注。
	Note *ui.Signal[string]
	// Minutes 是学习时长（分钟）。
	Minutes *ui.Signal[float64]
	// Err 是校验失败时的提示。
	Err *ui.Signal[string]
}

// ConfirmState 是一个确认弹窗。
type ConfirmState struct {
	// Open 表示弹窗是否显示。
	Open *ui.Signal[bool]
	// Title 与 Message 是标题与正文。
	Title, Message *ui.Signal[string]
	// Yes 是确认按钮的文字。
	Yes *ui.Signal[string]
	// YesFunc 是确认后的动作。
	YesFunc func()
}

// OnboardingState 是首次启动时的用户名引导。
type OnboardingState struct {
	// Open 表示引导是否显示。
	Open *ui.Signal[bool]
	// Name 是输入框里的称呼。
	Name *ui.Signal[string]
	// Err 是校验提示。
	Err *ui.Signal[string]
}

// UpdateState 是自动更新的进度与结果。
type UpdateState struct {
	// Checking 表示正在检查。
	Checking *ui.Signal[bool]
	// Installing 表示正在下载安装。
	Installing *ui.Signal[bool]
	// Progress 是安装进度 0–1。
	Progress *ui.Signal[float64]
	// Err 是上一次检查或安装的错误。
	Err *ui.Signal[string]
	// Version 是新版本号；空表示已是最新。
	Version *ui.Signal[string]
	// Notes 是新版本的更新说明。
	Notes *ui.Signal[string]
	// available 是待安装的更新，只在主线程读写。
	available *mygo.Update
}

// Toast 是一条待展示的提示。
type Toast struct {
	// Title 是标题，也用作去重 ID。
	Title string
	// Desc 是补充说明。
	Desc string
	// Type 是 "error" 时显示为错误样式。
	Type string
	// Action 是动作按钮文字，OnAct 是点击动作。
	Action string
	OnAct  func()
}

// New 载入数据库，建立应用状态。
//
// 参数 s 是已经打开的数据库；返回的状态里已经包含今天这一天。
func New(s *store.Store) (*App, error) {
	days, err := s.Days()
	if err != nil {
		return nil, err
	}
	todos, err := s.Todos()
	if err != nil {
		return nil, err
	}
	notes, err := s.Notes()
	if err != nil {
		return nil, err
	}
	settings_this, err := s.Settings()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	a := &App{
		Store:     s,
		Router:    ui.NewRouter("/"),
		Today:     ui.NewSignal(utils.Today()),
		Now:       ui.NewSignal(now),
		Days:      ui.NewSignalFunc(days, always[[]studylog.Day]),
		Todos:     ui.NewSignalFunc(todos, always[[]todo.Todo]),
		Notes:     ui.NewSignalFunc(notes, always[[]journal.Note]),
		Settings:  ui.NewSignal(settings_this),
		Maximized: ui.NewSignal(false),
		Dark:      ui.NewSignal(settings_this.Theme != settings.ThemeLight),

		LastDark: ui.NewSignal(false),

		Query:         ui.NewSignal(""),
		SubjectFilter: ui.NewSignal(""),
		FocusSearch:   ui.NewSignal(false),
		RevealDate:    ui.NewSignal(""),

		TodoDraft:  ui.NewSignal(""),
		TodoDue:    ui.NewSignal(time.Time{}),
		CalView:    ui.NewSignal(now),
		TodoFilter: ui.NewSignal(0),
		FocusInput: ui.NewSignal(false),
		CalMonth:   ui.NewSignal(month),
		DuePicker:  ui.NewSignal(false),

		NoteQuery: ui.NewSignal(""),

		Editor: EditorState{
			Open:    ui.NewSignal(false),
			Date:    ui.NewSignal(now),
			Subject: ui.NewSignal(""),
			Chapter: ui.NewSignal(""),
			Section: ui.NewSignal(""),
			Points:  ui.NewSignal(""),
			Note:    ui.NewSignal(""),
			Minutes: ui.NewSignal(0.0),
			Err:     ui.NewSignal(""),
		},
		Confirm: ConfirmState{
			Open:    ui.NewSignal(false),
			Title:   ui.NewSignal(""),
			Message: ui.NewSignal(""),
			Yes:     ui.NewSignal(""),
		},
		Onboarding: OnboardingState{
			Open: ui.NewSignal(false),
			Name: ui.NewSignal(""),
			Err:  ui.NewSignal(""),
		},
		NoteEditor: NoteEditorState{
			Open: ui.NewSignal(false),
			Date: ui.NewSignal(now),
			Text: ui.NewSignal(""),
			Err:  ui.NewSignal(""),
		},

		BG:          ui.NewSignal[*ui.Bitmap](nil),
		BGCopyright: ui.NewSignal(""),
		BGLoading:   ui.NewSignal(false),

		Update: UpdateState{
			Checking:   ui.NewSignal(false),
			Installing: ui.NewSignal(false),
			Progress:   ui.NewSignal(0.0),
			Err:        ui.NewSignal(""),
			Version:    ui.NewSignal(""),
			Notes:      ui.NewSignal(""),
		},
		ReleaseNotes: ui.NewSignal(""),
		BackupSeq:    ui.NewSignal(0),

		ToastSeq: ui.NewSignal(0),
	}
	a.EnsureToday()
	// 页面之间淡入淡出：从首页进二级页不再横滑，切换都在原地。
	a.Router.Transition = ui.PageFade
	return a, nil
}

// Start 做那些要等窗口就绪之后才能开始的事：引导、背景图、备份、更新检查。
func (a *App) Start() {
	a.ApplyLanguage()
	refreshShellIcons()
	if !a.Settings.Peek().Onboarded {
		a.Onboarding.Name.Set(a.Settings.Peek().UserName)
		a.Onboarding.Open.Set(true)
	}
	a.LoadBackground()
	a.AutoBackup()
	a.CheckForUpdatesLater()
	go a.rolloverLoop()
}

// rolloverLoop 每分钟看一眼日期，跨零点时把 Today 换成新的一天。
//
// 视图只运行一次，所以「今天」不能靠每帧的渲染来更新。
func (a *App) rolloverLoop() {
	for {
		time.Sleep(time.Minute)
		now := time.Now()
		a.Post(func() { a.Now.Set(now) })
		if today := utils.Today(); today != a.Today.Peek() {
			a.Post(func() { a.RollOver() })
		}
	}
}

// DayShown 返回某一天的记录，并跟随数据变化（给界面用）。
func (a *App) DayShown(date string) studylog.Day {
	for _, d := range a.Days.Get() {
		if d.Date == date {
			return d
		}
	}
	return studylog.Day{Date: date, Entries: []studylog.Entry{}}
}

// SetWindow 记住主窗口，供后台任务请求重绘、文件对话框使用。
func (a *App) SetWindow(w *mygo.Window) {
	a.Win = w
	if w == nil {
		return
	}
	a.Maximized.Set(w.IsMaximized())
	w.OnMaximize(func() { a.Maximized.Set(true) })
	w.OnUnmaximize(func() { a.Maximized.Set(false) })
}

// SetReleaseNotes 传入 CHANGELOG.md 的内容，设置页会展示当前版本的说明。
func (a *App) SetReleaseNotes(changelog string) {
	a.ReleaseNotes.Set(ExtractReleaseNotes(changelog, mygo.App.Version()))
}

// ---------------------------------------------------------------- 日期与学记

// DayIndex 返回某一天在 Days 里的下标，没有为 -1。
func (a *App) DayIndex(date string) int {
	days := a.Days.Peek()
	for i := range days {
		if days[i].Date == date {
			return i
		}
	}
	return -1
}

// Day 返回某一天的记录；不存在时返回一个空 Day（不写库）。
func (a *App) Day(date string) studylog.Day {
	if i := a.DayIndex(date); i >= 0 {
		return a.Days.Peek()[i]
	}
	return studylog.Day{Date: date, Entries: []studylog.Entry{}}
}

// EnsureToday 保证今天在列表里，这样「今天」永远有一张可以落笔的卡片。
func (a *App) EnsureToday() {
	today := a.Today.Peek()
	if a.DayIndex(today) >= 0 {
		return
	}
	days := a.Days.Peek()
	pos := sort.Search(len(days), func(i int) bool { return days[i].Date <= today })
	days = append(days, studylog.Day{})
	copy(days[pos+1:], days[pos:])
	days[pos] = studylog.Day{Date: today, Entries: []studylog.Entry{}}
	a.Days.Set(days)
}

// RollOver 处理跨零点：应用一直开着的时候，「今天」要跟着日期走。
func (a *App) RollOver() {
	today := utils.Today()
	if today == a.Today.Peek() {
		return
	}
	a.Today.Set(today)
	a.EnsureToday()
}

// Upsert 把一天写进内存列表，并保持按日期倒序。
func (a *App) Upsert(day studylog.Day) {
	days := a.Days.Peek()
	if i := a.DayIndex(day.Date); i >= 0 {
		days[i] = day
		a.Days.Notify()
		return
	}
	pos := 0
	for pos < len(days) && days[pos].Date > day.Date {
		pos++
	}
	days = append(days, studylog.Day{})
	copy(days[pos+1:], days[pos:])
	days[pos] = day
	a.Days.Set(days)
}

// Persist 把某一天的记录写进数据库，并清掉已经空掉的日子。
//
// 参数 date 是这一天的 "2006-01-02"；写入失败会弹一条错误提示。
func (a *App) Persist(date string) {
	i := a.DayIndex(date)
	if i < 0 {
		return
	}
	if err := a.Store.SaveDay(a.Days.Peek()[i]); err != nil {
		a.ToastError(locales.ErrorSaveFailed(), err.Error())
		return
	}
	a.PruneEmpty()
}

// PruneEmpty 丢掉「已经不是今天、且没有学习记录」的日子。
func (a *App) PruneEmpty() {
	days := a.Days.Peek()
	today := a.Today.Peek()
	kept := days[:0]
	for _, d := range days {
		if d.HasEntries() || d.Date == today {
			kept = append(kept, d)
		}
	}
	a.Days.Set(kept)
}

// SaveSettings 把设置写进数据库。
func (a *App) SaveSettings() {
	if err := a.Store.SaveSettings(a.Settings.Peek()); err != nil {
		a.ToastError(locales.ErrorSaveSettingsFailed(), err.Error())
	}
}

// ---------------------------------------------------------------- 统计

// TodayEntryCount 返回今天写了几条学习记录。
func (a *App) TodayEntryCount() int {
	today := a.Today.Get()
	days := a.Days.Get()
	for i := range days {
		if days[i].Date == today {
			return len(days[i].Entries)
		}
	}
	return 0
}

// OpenTodoCount 返回全部未完成的待办数。
func (a *App) OpenTodoCount() int {
	n := 0
	for _, t := range a.Todos.Get() {
		if !t.Done {
			n++
		}
	}
	return n
}

// DaysWritten 返回写过学记的天数。
func (a *App) DaysWritten() int {
	n := 0
	for _, d := range a.Days.Get() {
		if d.HasEntries() {
			n++
		}
	}
	return n
}

// Summary 汇总全库的规模，设置页会用。
func (a *App) Summary() (days, entries, points, todos int) {
	for _, d := range a.Days.Get() {
		if !d.HasEntries() {
			continue
		}
		days++
		entries += len(d.Entries)
		points += d.PointCount()
	}
	return days, entries, points, len(a.Todos.Get())
}

// HasEntries 报告某天有没有记录，侧边栏日历用它打点。
func (a *App) HasEntries(date string) bool {
	days := a.Days.Get()
	for i := range days {
		if days[i].Date == date {
			return days[i].HasEntries()
		}
	}
	return false
}

// Streak 计算连续记录的天数。
//
// 今天还没写不算断：从昨天往前数，昨天写过就仍然连续。
func (a *App) Streak() int {
	today := a.Today.Get()
	day := utils.MustDate(today)
	if day.IsZero() {
		return 0
	}
	if !a.HasEntries(today) {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for ; n < 3650; n++ {
		if !a.HasEntries(day.Format(utils.DateLayout)) {
			break
		}
		day = day.AddDate(0, 0, -1)
	}
	return n
}

// ---------------------------------------------------------------- 提示

// Toast 是一条普通提示。
func (a *App) Toast(title, desc string) {
	a.pushToast(Toast{Title: title, Desc: desc})
}

// ToastError 是一条错误提示。
func (a *App) ToastError(title, desc string) {
	a.pushToast(Toast{Title: title, Desc: desc, Type: "error"})
}

// ToastUndo 是一条可撤销的提示。
//
// 参数 action 是动作按钮的文字，undo 是点它以后执行的动作。
func (a *App) ToastUndo(title, action string, undo func()) {
	a.pushToast(Toast{Title: title, Action: action, OnAct: undo})
}

// pushToast 把提示排进队列，并叫醒界面来取。
func (a *App) pushToast(t Toast) {
	a.toasts = append(a.toasts, t)
	a.ToastSeq.Set(a.ToastSeq.Peek() + 1)
}

// TakeToasts 取走攒下的提示，交给界面展示。
func (a *App) TakeToasts() []Toast {
	out := a.toasts
	a.toasts = nil
	return out
}

// Post 把 fn 放到主线程执行；没有窗口时直接执行。
//
// 后台 goroutine 改界面状态（包括弹提示）一律经过它。
func (a *App) Post(fn func()) {
	if a.Win != nil {
		a.Win.Update(fn)
		return
	}
	fn()
}

// MinimizeWindow 最小化窗口。没有窗口（测试）时什么也不做。
func (a *App) MinimizeWindow() {
	if a.Win != nil {
		a.Win.Minimize()
	}
}

// ToggleMaximizeWindow 在最大化与还原之间切换。
func (a *App) ToggleMaximizeWindow() {
	if a.Win != nil {
		a.Win.ToggleMaximize()
	}
}

// CloseWindow 关闭窗口。
func (a *App) CloseWindow() {
	if a.Win != nil {
		a.Win.Close()
	}
}

// Sidebar 是左侧导航
func (a *App) Sidebar() ui.Element {
	p := design.PaletteOf()
	side := ui.Column().Style(
		s.Width(244), s.NoShrink(true), s.Height(s.Fill),
		s.Background(p.SurfaceContainerLow), s.Gap(4), s.Padding(12),
	)

	side.Children(func() {
		components.Brand()

		ui.Dynamic(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				components.NavItem(components.NavItemProps{
					Icon: icon.Home, Label: locales.NavHome(), Active: a.Router.Path() == "/",
					OnClick: func() { a.Router.Push("/") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.Book, Label: locales.NavStudy(), Badge: a.TodayEntryCount(), Active: a.Router.Path() == "/study",
					OnClick: func() { a.Router.Push("/study") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.Note, Label: locales.NavJournal(), Badge: a.TodayNoteCount(), Active: a.Router.Path() == "/notes",
					OnClick: func() { a.Router.Push("/notes") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.CheckCircle, Label: locales.NavTodo(), Badge: a.OpenTodoCount(), Active: a.Router.Path() == "/todo",
					OnClick: func() { a.Router.Push("/todo") },
				})
				components.NavItem(components.NavItemProps{
					Icon: icon.Settings, Label: locales.NavSettings(), Active: a.Router.Path() == "/settings",
					OnClick: func() { a.Router.Push("/settings") },
				})

			})

		})

		ui.Spacer()

		ui.Dynamic(func() {
			components.MonthCalendar(
				a.CalMonth, a.Today.Get(),
				func(date string) bool { return a.HasEntries(date) },
				func(date string) { a.RevealDate.Set(date); a.Router.Push("/study") },
			)
		})

		ui.Dynamic(func() { components.SidebarFooter(a.Dark.Get(), a.ToggleTheme) })

	})
	return side
}

// ConfirmDialog 是全局的确认框：删除记录、恢复备份都用它。
func (a *App) ConfirmDialog() {
	p := design.PaletteOf()
	components.Dialog(a.Confirm.Open, func() {
		ui.Text(a.Confirm.Title).Style(s.FontSize(design.FontHeading), s.FontWeight(600), s.TextColor(p.OnSurface))
		ui.Text(a.Confirm.Message).Style(s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.55))
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(4, 0, 0)).Children(func() {
			ui.Spacer()
			components.TextButton("confirm-cancel", locales.CommonCancel(), func() {
				a.Confirm.Open.Set(false)
			})
			components.FilledButton("confirm-yes", a.Confirm.Yes, nil, func() {
				a.Confirm.Open.Set(false)
				if f := a.Confirm.YesFunc; f != nil {
					f()
				}
			})
		})
	})
}

// OnboardingDialog 是首次启动时询问称呼的弹窗。
func (a *App) OnboardingDialog() {
	ui.Watch(func() bool { return a.Onboarding.Open.Get() }, func(open bool, _ bool) {
		if open {
			return
		}
		st := a.Settings.Peek()
		if !st.Onboarded {
			st.Onboarded = true
			a.Settings.Set(st)
			a.SaveSettings()
		}
	})

	ui.Show(func() bool { return a.Onboarding.Open.Get() }, func() {
		p := design.PaletteOf()
		ob := &a.Onboarding

		components.Dialog(ob.Open, func() {
			ui.Column().Style(s.Width(420), s.Gap(16)).Children(func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Text(locales.HomeLetGetAcquainted()).Style(
						s.FontSize(design.FontHero), s.FontWeight(600), s.TextColor(p.OnSurface))
					ui.Text(locales.HomeDisplayNameHint()).Style(
						s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.6))
				})

				ui.Field(locales.FieldDisplayName(), func() {
					in := ui.TextInput(ob.Name).
						MaxLength(24).
						Placeholder(locales.HomeNameExample())
					in.OnSubmit(a.FinishOnboarding)
					el := in.Label(locales.FieldDisplayName()).Key("onboarding-name").AutoFocus()
					ui.Watch(func() string { return ob.Err.Get() }, func(v, _ string) {
						if v != "" && el.Valid() {
							el.Focus()
						}
					})
				})

				ui.Show(func() bool { return ob.Err.Get() != "" }, func() {
					ui.Text(func() string { return ob.Err.Get() }).Style(
						s.FontSize(design.FontSmall), s.TextColor(p.Error))
				})

				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					components.TextButton("onboarding-skip", locales.CommonSkip(), a.SkipOnboarding)
					ui.Spacer()
					components.FilledButton("onboarding-start", locales.HomeGetStarted(), nil, a.FinishOnboarding)
				})
			})
		})
	})
}
