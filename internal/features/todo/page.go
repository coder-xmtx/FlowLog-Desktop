package todo

import (
	"strings"

	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Page 渲染待办页：新待办的输入行、重要级与截止日期选择、完成进度、筛选与
// 待办列表。
//
// 参数 service 是待办服务，页面只通过它读写数据；返回的界面由记录模式的内容
// 区容纳，不含侧边栏与标题栏。所有数据读取都发生在信号绑定里（Show、Dynamic、
// Watch、For、样式函数），页面本身只搭一次结构。
func Page(service *Service) ui.Element {
	palette := design.PaletteOf()
	size := ui.Current().Size()

	// ui.Segmented 只接受 *ui.Signal[int]，而业务层的筛选条件是带类型的
	// *ui.Signal[Filter]；这里用一个整数镜像驱动分段控件，变化再写回业务信号。
	// 页面是唯一修改筛选条件的地方（空状态里的“查看已完成/查看全部”也走它）。
	filterIndex := ui.NewSignal(int(service.Filter().Peek()))
	ui.Watch(filterIndex.Get, func(index int, _ int) {
		service.Filter().Set(Filter(index))
	})
	setFilter := func(filter Filter) {
		service.Filter().Set(filter)
		filterIndex.Set(int(filter))
	}

	// 弹层的打开信号必须放在 Popover 外面：Popover 的内容只在打开期间存在。
	priorityOpen := ui.NewSignal(false)
	dueOpen := ui.NewSignal(false)

	// 列表视图只在这里算一次，For 与空状态都读它；它跟着待办与筛选条件变。
	visible := ui.NewMemoFunc(service.Visible, nil)

	page := ui.Column().Style(s.Grow(1), s.MinWidth(0))
	page.Children(func() {
		components.PageHeader(
			locales.TodoTitle(),
			func() string {
				done, total := service.Progress()
				if total == 0 {
					return locales.TodoNoTodos()
				}
				return locales.TodoDoneCount(done, total)
			},
			func() {
				segmented := ui.Segmented(filterIndex,
					locales.CommonAll(), locales.TodoInProgress(), locales.TodoCompleted())
				segmented.Key("todo-filter").Label(locales.CommonFilter())
			},
		)

		// 输入行：标题输入、重要级、截止日期、添加按钮。
		ui.Row().Style(s.Gap(10), s.Padding(2, 32, 12)).Children(func() {
			input := ui.TextInput(service.Draft())
			input.Placeholder(locales.TodoAddPlaceholder())
			input.OnSubmit(service.Add)
			input.Label(locales.TodoNew()).Key("todo-input").Style(
				s.Height(design.ControlHeight), s.Grow(1),
			)
			ui.Watch(service.FocusInput().Get, func(focused bool, _ bool) {
				if !focused {
					return
				}
				input.Focus()
				service.FocusInput().Set(false)
			})

			priorityPicker(service, priorityOpen)
			duePicker(service, dueOpen)

			addButton := components.FilledButton("todo-add", locales.CommonAdd(), icon.Plus, service.Add)
			addButton.Disabled(func() bool {
				return strings.TrimSpace(service.Draft().Get()) == ""
			})
		})

		// 进度条：只在有内容时出现，已完成数变化时整行重建。
		ui.Dynamic(func() {
			done, total := service.Progress()
			if total == 0 {
				return
			}
			ui.Row().Style(s.Gap(12), s.Align(s.Center), s.Padding(0, 32, 10)).Children(func() {
				ui.ProgressBar(float64(done)/float64(total)).Style(s.Grow(1), s.Height(6))
				ui.Text(locales.TodoDoneRatio(done, total)).Style(
					s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant))
				ui.Show(func() bool { return done > 0 }, func() {
					components.TextButton("clear-done", locales.TodoClearCompleted(), service.ClearDone)
				})
			})
		})

		// 列表与空状态：没有可见条目时换成引导，回来时重新挂载列表。
		ui.Show(
			func() bool { return len(visible.Get()) == 0 },
			func() { todoEmptyState(service, setFilter) },
			func() {
				ui.Column().Style(s.Padding(0, 32, 24)).Children(func() {
					ui.ScrollView().Style(
						s.MaxHeight(func() s.Length {
							height := size.Get().Height - 300
							if height < 160 {
								height = 160
							}
							return s.Px(height)
						}),
						s.Padding(8), s.Radius(design.RadiusMD),
						s.Background(design.CardSurface()), design.CardShadow(),
					).Children(func() {
						ui.For(visible, func(item Todo) string { return item.ID }, func(item Todo) {
							todoRow(service, item.ID)
						})
						ui.Text(locales.TodoSortHint()).Style(
							s.FontSize(design.FontTiny), s.TextColor(palette.OnSurfaceVariant),
							s.Padding(10, 6, 0),
						)
					})
				})
			},
		)
	})
	return page
}

// todoEmptyState 按筛选条件显示不同的空状态引导。
//
// 参数 service 是待办服务；参数 setFilter 切换筛选条件（空状态里的按钮用它）。
func todoEmptyState(service *Service, setFilter func(Filter)) {
	ui.Dynamic(func() {
		filter := service.Filter().Get()
		total := len(service.Todos().Get())
		switch {
		case total == 0:
			components.EmptyState(icon.Inbox, locales.TodoNoTodos(), locales.TodoAddHint(), "", nil)
		case filter == FilterOpen:
			components.EmptyState(icon.CheckCircle, locales.TodoNoInProgress(), locales.TodoRemainingHint(),
				locales.TodoViewCompleted(), func() { setFilter(FilterDone) })
		case filter == FilterDone:
			components.EmptyState(icon.Clock, locales.TodoNoCompleted(), locales.TodoAfterCompleteHint(),
				locales.CommonViewAll(), func() { setFilter(FilterAll) })
		default:
			components.EmptyState(icon.Inbox, locales.TodoNoMatching(), "",
				locales.CommonViewAll(), func() { setFilter(FilterAll) })
		}
	})
}

// todoRow 画一条待办。
//
// 参数 service 是待办服务；参数 id 是这条待办的主键。行内的数据读取放在
// Dynamic 里：待办被勾选、改重要级或删除后，这一行会跟着重画。
// 复制与删除按钮始终占位，只在鼠标移到这一行时才显示——按需插入按钮会让
// 行高变化，列表跟着跳动。
func todoRow(service *Service, id string) {
	palette := design.PaletteOf()
	hovered := ui.NewSignal(false)

	row := ui.Row().Key("todo-row-"+id).Style(
		s.Height(design.ListRowHeight), s.Gap(12), s.Align(s.Center),
		s.Padding(0, 12), s.Radius(design.RadiusSM),
		design.HoverLayer(palette.OnSurface),
	)
	row.OnHover(func(hover bool) { hovered.Set(hover) })

	row.Children(func() {
		ui.Dynamic(func() {
			item, found := service.ByID(id)
			if !found {
				return
			}
			today := service.Today()

			// 勾选框用行内的本地信号：它先变，再把完成状态写回服务。
			done := ui.NewSignal(item.Done)
			ui.Watch(done.Get, func(checked bool, _ bool) {
				current, ok := service.ByID(id)
				if !ok || current.Done == checked {
					return
				}
				service.Toggle(id, checked)
			})
			checkbox := components.Checkbox("todo-cb-"+id, done, item.Title)
			checkbox.Tooltip(locales.TodoToggle())

			titleColor := func() s.Color {
				if done.Get() {
					return palette.OnSurfaceVariant
				}
				return palette.OnSurface
			}
			ui.Text(item.Title).Style(
				s.FontSize(design.FontBody), s.Grow(1), s.MinWidth(0), s.SingleLine(true),
				s.TextColor(titleColor),
				s.Dynamic(func() s.Attr {
					if done.Get() {
						return s.Strikethrough(true)
					}
					return s.Attr{}
				}),
			)

			// 重要级芯片：只在设置过时出现，颜色对应高低。
			if item.Priority != PriorityNone {
				components.ChipWithIcon(icon.Flag, priorityLabel(item.Priority), priorityTone(item.Priority))
			}

			// 截止日期芯片：颜色对应截止状态，已完成的待办用中性色。
			if item.DueOn != "" {
				components.Chip(item.DueLabel(today), dueTone(item.DueStateOf(today), item.Done))
			}

			copyButton := components.IconButton("todo-copy-"+id, locales.TodoCopy(), icon.Copy, func() {
				current, ok := service.ByID(id)
				if !ok {
					return
				}
				ui.Current().WriteClipboard(current.Title)
				ui.Current().Toast(locales.CommonCopied())
			})
			hoverOnly(copyButton, hovered)

			deleteButton := components.IconButton("todo-del-"+id, locales.TodoDelete(), icon.Trash, func() {
				service.Delete(id)
			})
			hoverOnly(deleteButton, hovered)
		})
	})
}

// priorityPicker 在输入行里画出「重要级」按钮与它的弹层。
//
// 参数 service 是待办服务；参数 open 是弹层的打开信号，由页面持有。
// 弹层里四个选项对应四档重要级，当前档位前面显示一个对勾。
func priorityPicker(service *Service, open *ui.Signal[bool]) {
	palette := design.PaletteOf()

	label := func() string {
		return priorityLabel(service.Priority().Get())
	}
	anchor := components.OutlinedButton("todo-priority", label, icon.Flag, func() {
		open.Set(!open.Peek())
	})
	anchor.Tooltip(locales.TodoPrioritySet())

	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(
			s.Padding(6), s.Radius(design.RadiusMD),
			s.Background(palette.SurfaceContainerHigh), design.CardShadow(),
		)
		ui.Column().Style(s.Width(168), s.Gap(2)).Children(func() {
			for _, priority := range []Priority{PriorityNone, PriorityLow, PriorityMedium, PriorityHigh} {
				chosen := priority
				optionLabel := func() string {
					mark := "  "
					if service.Priority().Get() == chosen {
						mark = "✓ "
					}
					return mark + priorityLabel(chosen)
				}
				components.MenuButton("todo-priority-"+chosen.String(), optionLabel, func() {
					service.Priority().Set(chosen)
					open.Set(false)
					service.FocusInput().Set(true)
				})
			}
		})
	})
}

// priorityLabel 返回重要级在界面上的文字。
//
// 参数 priority 是要显示的重要级。
func priorityLabel(priority Priority) string {
	switch priority {
	case PriorityLow:
		return locales.TodoPriorityLow()
	case PriorityMedium:
		return locales.TodoPriorityMedium()
	case PriorityHigh:
		return locales.TodoPriorityHigh()
	default:
		return locales.TodoPriorityNone()
	}
}

// priorityTone 返回重要级芯片的语气：高红、中黄、低辅色、未设置为中性。
//
// 参数 priority 是待办的重要级。
func priorityTone(priority Priority) components.Tone {
	switch priority {
	case PriorityHigh:
		return components.ToneError
	case PriorityMedium:
		return components.ToneWarning
	case PriorityLow:
		return components.ToneSecondary
	default:
		return components.ToneNeutral
	}
}

// dueTone 返回截止日期芯片的语气：过期红、今天主色、明天辅色、其余中性；
// 已完成的待办一律中性，避免列表底部一片红。
//
// 参数 state 是截止状态；参数 done 表示待办是否已完成。
func dueTone(state DueState, done bool) components.Tone {
	if done {
		return components.ToneNeutral
	}
	switch state {
	case DueOverdue:
		return components.ToneError
	case DueToday:
		return components.TonePrimary
	case DueTomorrow:
		return components.ToneSecondary
	default:
		return components.ToneNeutral
	}
}

// hoverOnly 让一对操作按钮平时隐藏、鼠标移到所在行时出现，但一直占着位置，
// 因此悬停不会改变行高与列表布局。
//
// 参数 element 是按钮；参数 hovered 是这一行是否被悬停的信号。
func hoverOnly(element ui.Element, hovered *ui.Signal[bool]) {
	element.Style(s.Opacity(func() float32 {
		if hovered.Get() {
			return 1
		}
		return 0
	}))
	element.IgnoreInput(func() bool { return !hovered.Get() })
}

// DueLabel 返回截止日期给人看的文案；参数 today 是今天的日期 "2006-01-02"。
//
// 这个方法定义在页面文件里而不是 entity.go：数据模型保持不依赖本地化文案，
// 由界面层负责把截止状态换成当前语言的说法。
func (t Todo) DueLabel(today string) string {
	switch t.DueStateOf(today) {
	case DueOverdue:
		if dueOn := strings.TrimSpace(t.DueOn); dueOn != "" {
			return locales.TodoOverdueWith(utils.DisplayDate(dueOn))
		}
		return locales.TodoOverdue()
	case DueToday:
		return locales.TodoDueToday()
	case DueTomorrow:
		return locales.TodoDueTomorrow()
	case DueLater:
		if dueOn := strings.TrimSpace(t.DueOn); dueOn != "" {
			return utils.DisplayDate(dueOn)
		}
	}
	return ""
}
