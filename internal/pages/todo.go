package pages

import (
	"strings"
	"time"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/features/todo"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Todo 是待办页：全部待办的列表，可按状态筛选，输入行可以顺便设截止日期。
func Todo(a *app.App) {
	p := design.PaletteOf()

	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		components.PageHeader(locales.TodoTitle(), func() string {
			done, total := todo.TodoProgress(a.Todos.Get())
			if total == 0 {
				return locales.TodoNoTodos()
			}
			return locales.TodoDoneCount(done, total)
		}, func() {
			ui.Segmented(a.TodoFilter, locales.CommonAll(), locales.TodoInProgress(), locales.TodoCompleted()).
				Key("todo-filter").Label(locales.CommonFilter())
		})

		// 输入行：内容 + 可选的截止日期 + 添加
		ui.Row().Style(s.Gap(10), s.Padding(2, 32, 12)).Children(func() {
			input := ui.TextInput(a.TodoDraft).Placeholder(locales.TodoAddPlaceholder())
			input.OnSubmit(func() { a.AddTodo() })
			input.Label(locales.TodoNew()).Key("todo-input").
				Style(s.Height(design.ControlHeight), s.Grow(1))
			ui.Watch(a.FocusInput.Get, func(v bool, _ bool) {
				if v {
					input.Focus()
					a.FocusInput.Set(false)
				}
			})

			duePicker(a)

			add := components.FilledButton("todo-add", locales.CommonAdd(), icon.Plus, a.AddTodo)
			add.Disabled(func() bool { return strings.TrimSpace(a.TodoDraft.Get()) == "" })
		})

		// 进度
		ui.Dynamic(func() {
			done, total := todo.TodoProgress(a.Todos.Get())
			if total == 0 {
				return
			}
			ui.Row().Style(s.Gap(12), s.Align(s.Center), s.Padding(0, 32, 10)).Children(func() {
				ui.ProgressBar(float64(done)/float64(total)).Style(s.Grow(1), s.Height(6))
				ui.Text(locales.TodoDoneRatio(done, total)).Style(
					s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
				ui.Show(func() bool { return done > 0 }, func() {
					components.TextButton("clear-done", locales.TodoClearCompleted(), a.ClearDone)
				})
			})
		})

		rows := ui.NewMemoFunc(a.VisibleTodos, func(x, y []todo.Todo) bool { return false })
		size := ui.Current().Size()

		// 列表放在一张卡片里，卡片贴着内容高度；待办多了才滚动。
		ui.Column().Style(s.Padding(0, 32, 24)).Children(func() {
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				todoEmptyState(a)
			}, func() {
				ui.ScrollView().Style(
					s.MaxHeight(func() s.Length {
						h := size.Get().Height - 300
						if h < 160 {
							h = 160
						}
						return s.Px(h)
					}),
					s.Padding(8), s.Radius(design.RadiusMD),
					s.Background(cardSurface()),
					s.Shadow(
						s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(23, 32, 74, 0.04)},
						s.BoxShadow{Y: 6, Blur: 16, Color: s.RGBA(23, 32, 74, 0.05)},
					),
				).ScrollbarAxes(false, true).Children(func() {
					ui.For(rows, func(t todo.Todo) string { return t.ID }, func(t todo.Todo) {
						todoRow(a, t.ID)
					})
					ui.Text(locales.TodoSortHint()).Style(
						s.FontSize(design.FontTiny), s.TextColor(p.OnSurfaceVariant), s.Padding(10, 4, 0))
				})
			})
		})
	})
}

// todoEmptyState 是各种「没有内容」时的引导。
func todoEmptyState(a *app.App) {
	ui.Dynamic(func() {
		filter := a.TodoFilter.Get()
		total := len(a.Todos.Get())
		switch {
		case total == 0:
			components.EmptyState(icon.Inbox, locales.TodoNoTodos(),
				locales.TodoAddHint(), "", nil)
		case filter == 1:
			components.EmptyState(icon.CheckCircle, locales.TodoNoInProgress(),
				locales.TodoRemainingHint(), locales.TodoViewCompleted(), func() { a.TodoFilter.Set(2) })
		case filter == 2:
			components.EmptyState(icon.Clock, locales.TodoNoCompleted(),
				locales.TodoAfterCompleteHint(), locales.CommonViewAll(), func() { a.TodoFilter.Set(0) })
		default:
			components.EmptyState(icon.Inbox, locales.TodoNoMatching(), "",
				locales.CommonViewAll(), func() { a.TodoFilter.Set(0) })
		}
	})
}

// todoRow 是一条待办。
//
// 复制与删除按钮始终占位，只在鼠标移到这一行时才显示：
// 如果按需插入按钮，行高会变，列表会跟着跳动。
func todoRow(a *app.App, id string) ui.Element {
	p := design.PaletteOf()
	hovered := ui.NewSignal(false)

	row := ui.Row().Key("todo-row-"+id).Style(
		s.Height(44), s.Gap(12), s.Align(s.Center), s.Padding(0, 12), s.Radius(design.RadiusSM),
		design.HoverLayer(p.OnSurface),
	)
	row.OnHover(func(in bool) { hovered.Set(in) })

	row.Children(func() {
		ui.Dynamic(func() {
			todo_this, ok := a.TodoByID(id)
			if !ok {
				return
			}
			today := a.Today.Get()

			done := ui.NewSignal(todo_this.Done)
			ui.Watch(done.Get, func(v bool, _ bool) {
				if t, ok := a.TodoByID(id); ok && t.Done != v {
					t.Done = v
					a.SaveTodo(t)
				}
			})
			cb := components.Checkbox("todo-cb-"+id, done, todo_this.Text)
			cb.Tooltip(locales.TodoToggle())

			color := func() s.Color {
				if done.Get() {
					return p.OnSurfaceVariant
				}
				return p.OnSurface
			}
			ui.Text(todo_this.Text).Style(
				s.FontSize(design.FontBody), s.Grow(1), s.SingleLine(true),
				s.TextColor(color),
				s.Dynamic(func() s.Attr {
					if done.Get() {
						return s.Strikethrough(true)
					}
					return s.Attr{}
				}),
			)

			if todo_this.Due != "" {
				tone := components.ToneNeutral
				switch todo_this.DueStateOf(today) {
				case todo.DueOverdue:
					tone = components.ToneError
				case todo.DueToday:
					tone = components.TonePrimary
				case todo.DueTomorrow:
					tone = components.ToneSecondary
				}
				if todo_this.Done {
					tone = components.ToneNeutral
				}
				components.Chip(todo_this.DueLabel(today), tone)
			}

			copyBtn := components.IconButton("todo-copy-"+id, locales.TodoCopy(), icon.Copy, func() {
				if t, ok := a.TodoByID(id); ok {
					ui.Current().WriteClipboard(t.Text)
					a.Toast(locales.CommonCopied(), t.Text)
				}
			})
			hoverOnly(copyBtn, hovered)

			del := components.IconButton("todo-del-"+id, locales.TodoDelete(), icon.Trash, func() {
				a.DeleteTodo(id)
			})
			hoverOnly(del, hovered)
		})
	})
	return row
}

// duePicker 是输入行里的「截止日期」按钮与它的弹层。
//
// 弹层左边是快捷选项，右边是日历：日历用 Browse 模式，翻月份只移动视图，
// 只有点具体某一天才会选定日期并关掉弹层——否则翻月会被当成选日期。
func duePicker(a *app.App) {
	p := design.PaletteOf()

	label := func() string {
		due := a.TodoDue.Get()
		if due.IsZero() {
			return locales.FieldDueDate()
		}
		return locales.TodoDueOn(due.Format(utils.ShortDateLayout()))
	}
	anchor := components.OutlinedButton("todo-due", label, icon.Calendar, a.ToggleDuePicker)

	ui.Popover(anchor, a.DuePicker, func(panel ui.Element) {
		ui.Row().Style(s.Gap(18), s.Padding(10)).Children(func() {
			// 左边：快捷选项
			ui.Column().Style(s.Width(120), s.Gap(4)).Children(func() {
				ui.Text(locales.FieldDueDate()).Style(
					s.FontSize(design.FontCaption), s.FontWeight(600),
					s.TextColor(p.OnSurfaceVariant), s.Padding(0, 10, 6))
				components.MenuButton("due-today", locales.DateToday(), func() { a.SetDue(0) })
				components.MenuButton("due-tomorrow", locales.DateTomorrow(), func() { a.SetDue(1) })
				components.MenuButton("due-weekend", locales.DateThisWeekend(), a.SetWeekend)
				components.Divider()
				components.MenuButton("due-clear", locales.CommonClear(), a.ClearDue)
			})

			// 右边：日历只驱动 CalView；Browse 让翻月不选日期。
			cal := ui.Calendar(a.CalView).Browse()
			cal.OnChoose(func(day time.Time) {
				a.TodoDue.Set(day)
				a.DuePicker.Set(false)
				a.FocusInput.Set(true)
			})
			cal.Label(locales.FieldDueDate()).Key("due-calendar")
		})
	})
}

// hoverOnly 让按钮平时隐形、鼠标移到所在行时才出现，但一直占着位置。
func hoverOnly(el ui.Element, hovered *ui.Signal[bool]) {
	el.Style(s.Opacity(func() float32 {
		if hovered.Get() {
			return 1
		}
		return 0
	}))
	el.IgnoreInput(func() bool { return !hovered.Get() })
}
