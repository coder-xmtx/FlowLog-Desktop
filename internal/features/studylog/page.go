package studylog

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

// Page 构建记录模式里的学记页：页头（标题、筛选、搜索、写一条）、按天分组的
// 记录卡片列表，以及页面末尾的写记录底部弹窗。
//
// 参数 service 是学记服务。返回页面根元素：调用方应在视图里调用本函数，
// 把返回值放进内容区（页面自己会挂上弹窗，不需要再单独调用 EditorSheet）。
func Page(service *Service) ui.Element {
	root := ui.Column().Style(s.Grow(1), s.MinWidth(0))

	// 可见的日子由记忆值提供：天数、筛选、搜索词变化时列表跟着重算。
	rows := ui.NewMemoFunc(service.VisibleDays, func(_, _ []VisibleDay) bool { return false })

	// 科目下拉绑定的是「选项文字」；服务里的筛选值是空字符串表示全部科目。
	subjectChoice := ui.NewSignal(subjectOptionLabel(service.SubjectFilter().Peek()))
	ui.Watch(service.SubjectFilter().Get, func(subject, _ string) {
		subjectChoice.Set(subjectOptionLabel(subject))
	})

	root.Children(func() {
		components.PageHeader(locales.StudyTitle(), func() string {
			return pageSubtitle(service)
		}, func() {
			subjectSelect(service, subjectChoice)
			searchField(service)
			components.FilledButton("study-add", locales.StudyWrite(), icon.Plus, func() {
				service.OpenEditor("", "")
			})
		})

		ui.ScrollView().
			Style(s.Grow(1), s.Padding(2, 32, 26), s.Gap(design.SpaceLG)).
			Children(func() {
				ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
					ui.Show(func() bool { return service.HasFilter() }, func() {
						components.EmptyState(
							icon.Search,
							locales.StudyNoMatching(),
							locales.StudyTryDifferentKeyword(),
							locales.StudyClearFilters(),
							service.ClearFilters,
						)
					}, func() {
						components.EmptyState(
							icon.Book,
							locales.StudyNoEntries(),
							locales.StudyRecordHint(),
							locales.StudyWriteToday(),
							func() { service.OpenEditor("", "") },
						)
					})
				}, func() {
					// refs 记下每一天的卡片：侧边栏月历点中某一天时，
					// 用它把对应卡片滚到可见处。
					refs := make(map[string]*ui.Element, len(rows.Peek()))
					ui.For(rows, func(day VisibleDay) string { return day.Date }, func(day VisibleDay) {
						ref := &ui.Element{}
						refs[day.Date] = ref
						dayCard(service, day.Date).Ref(ref)
					})
					ui.Watch(func() string { return service.RevealDate().Get() }, func(date string, _ string) {
						if date == "" {
							return
						}
						if ref, ok := refs[date]; ok && ref.Valid() {
							ref.Reveal(ref.Bounds())
						}
						service.RevealDate().Set("")
					})
				})
			})
	})

	EditorSheet(service)
	return root
}

// subjectOptionLabel 把筛选值写成下拉框里显示的选项文字。
//
// 参数 subject 是服务里的科目筛选值；空字符串换成「全部科目」。
func subjectOptionLabel(subject string) string {
	if subject == "" {
		return locales.StudySubjectAll()
	}
	return subject
}

// pageSubtitle 生成页头副标题：有筛选时说明筛了什么、命中多少，否则是总览。
//
// 参数 service 是学记服务。应在绑定里调用：它读可见天数、筛选与统计信号。
func pageSubtitle(service *Service) string {
	subject := service.SubjectFilter().Get()
	query := strings.TrimSpace(service.Query().Get())
	if subject == "" && query == "" {
		stats := service.Stats()
		return locales.StudySummaryTotal(stats.Days, service.TotalPoints())
	}

	days, points := visibleSummary(service)
	switch {
	case subject != "" && query != "":
		return locales.StudySummaryBoth(subject, query, days, points)
	case subject != "":
		return locales.StudySummarySubject(subject, days, points)
	default:
		return locales.StudySummarySearch(query, days, points)
	}
}

// visibleSummary 统计当前筛选下命中的天数与要点数。
//
// 参数 service 是学记服务；返回命中的天数与要点条数。应在绑定里调用。
func visibleSummary(service *Service) (days, points int) {
	for _, day := range service.VisibleDays() {
		days++
		for _, entry := range day.Entries {
			points += entry.PointCount()
		}
	}
	return days, points
}

// subjectSelect 构建页头的科目筛选下拉框。
//
// 参数 service 是学记服务；choice 是下拉框自己的选中文字信号，与服务里的
// 筛选值双向同步（「全部科目」对应空字符串）。选项每次打开时按当前科目重算。
func subjectSelect(service *Service, choice *ui.Signal[string]) {
	options := func() []string {
		all := locales.StudySubjectAll()
		counts := service.SubjectCounts()
		subjects := make([]string, 0, len(counts)+1)
		subjects = append(subjects, all)
		for _, count := range counts {
			subjects = append(subjects, count.Name)
		}
		return subjects
	}

	ui.Select(choice, options).
		Key("study-subject").
		Label(locales.StudyFilterBySubject()).
		Tooltip(locales.StudyOnlyOneSubject()).
		Style(s.Width(168), s.Height(design.ControlHeight)).
		OnChange(func() {
			if choice.Peek() == locales.StudySubjectAll() {
				service.SubjectFilter().Set("")
				return
			}
			service.SubjectFilter().Set(choice.Peek())
		})
}

// searchField 构建页头的搜索框，并在收到焦点请求时把焦点交给它。
//
// 参数 service 是学记服务；搜索词直接写进服务信号，列表跟着筛选。
// 焦点请求来自工作区的 Ctrl/Cmd+F：页面处理完立即复位请求信号。
func searchField(service *Service) {
	field := ui.SearchField(service.Query()).
		Placeholder(locales.StudySubjectSearchHint()).
		Key("study-search").
		Label(locales.StudySearch()).
		Style(s.Width(220), s.Height(design.ControlHeight))

	ui.Watch(func() bool { return service.FocusSearch().Get() }, func(requested, _ bool) {
		if !requested {
			return
		}
		field.Focus()
		service.FocusSearch().Set(false)
	})
}

// dayCard 构建一天的学习记录卡片：日期头、记录列表，今天没有记录时给一句引导。
//
// 参数 service 是学记服务；date 是这一天的 "2006-01-02"。卡片内容放在 Dynamic
// 里，勾选要点、编辑或删除记录后跟着数据自己重画；悬停时右上角的删除按钮浮现，
// 但始终占着位置，不改变布局。
func dayCard(service *Service, date string) ui.Element {
	hovered := ui.NewSignal(false)

	card := ui.Column().
		Style(
			s.Padding(18, 20),
			s.Gap(12),
			s.Radius(design.RadiusMD),
			s.Background(design.CardSurface()),
			design.CardShadow(),
		).
		OnHover(hovered.Set)

	card.Children(func() {
		ui.Dynamic(func() {
			palette := design.PaletteOf()
			subject := service.SubjectFilter().Get()
			query := strings.TrimSpace(service.Query().Get())
			day := service.DayOf(date)
			entries := day.VisibleEntries(subject, query)
			// 有筛选、这一天又没有命中时，For 马上就会删掉这张卡片；这里先不画内容。
			if len(entries) == 0 && (subject != "" || query != "") {
				return
			}

			dayCardHeader(service, date, entries, hovered, palette)

			if len(entries) == 0 {
				ui.Row().Style(s.Align(s.Center), s.Gap(design.SpaceMD)).Children(func() {
					ui.Text(locales.StudyNoEntriesForDay()).
						Style(
							s.FontSize(design.FontBody),
							s.TextColor(palette.OnSurfaceVariant),
							s.Grow(1),
							s.Padding(2, 0),
						)
					components.TextButton("day-write-"+date, locales.StudyWriteToday(), func() {
						service.OpenEditor(date, "")
					})
				})
				return
			}

			for _, entry := range entries {
				entryBlock(service, entry, query)
			}
		})
	})

	return card
}

// dayCardHeader 构建卡片头部：日期、星期、相对日期的芯片、要点统计与删除按钮。
//
// 参数 service 是学记服务；date 是这一天的 "2006-01-02"；entries 是这一天
// 当前可见的记录；hovered 是卡片的悬停状态；palette 提供文字与图标颜色。
func dayCardHeader(
	service *Service,
	date string,
	entries []Entry,
	hovered *ui.Signal[bool],
	palette design.Palette,
) {
	points := 0
	done := 0
	for _, entry := range entries {
		points += entry.PointCount()
		done += entry.DonePointCount()
	}

	ui.Row().Style(s.Gap(design.SpaceSM+2), s.Align(s.Center)).Children(func() {
		ui.Text(utils.DisplayDate(date)).
			Style(s.FontSize(design.FontHeading), s.FontWeight(600), s.SingleLine(true), s.TextColor(palette.OnSurface))
		ui.Text(utils.Weekday(utils.MustDate(date))).
			Style(s.FontSize(design.FontSmall), s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true))
		if relative := utils.RelativeDay(date); relative != "" {
			components.Chip(relative, components.TonePrimary)
		}
		if points > 0 {
			summary := locales.StudyPointsCount(points)
			if done > 0 {
				summary += " · " + locales.StudyReviewCount(done)
			}
			ui.Text(summary).
				Style(s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true))
		}
		ui.Spacer()
		deleteButton := components.IconButton("del-"+date, locales.StudyDeleteDayEntries(), icon.Trash, func() {
			service.AskDeleteDay(date)
		})
		deleteButton.
			IgnoreInput(func() bool { return !hovered.Get() }).
			Style(s.Opacity(func() float32 {
				if hovered.Get() {
					return 1
				}
				return 0
			}))
	})
}

// entryBlock 构建一条学习记录：科目芯片、章节路径、时长、时刻、编辑按钮、
// 要点清单与备注。
//
// 参数 service 是学记服务；entry 是要画的记录；query 是当前搜索词，命中的
// 文字会带琥珀底色。
func entryBlock(service *Service, entry Entry, query string) {
	palette := design.PaletteOf()

	// 一条记录是一块“内嵌面板”：左边一条主色竖线区分层次，上面一行是科目与
	// 章节定位，下面是要点与备注；记录之间用留白分开，不再靠分隔线硬切。
	ui.Row().Key("entry-"+entry.ID).Style(
		s.Align(s.Stretch), s.Gap(12), s.Padding(12, 14),
		s.Radius(design.RadiusSM), s.Background(design.InsetSurface()),
	).Children(func() {
		ui.Box().Style(
			s.Width(3), s.Radius(2), s.Background(palette.Primary.Alpha(0.60)),
		)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				components.Chip(entry.Subject, components.TonePrimary)
				if topic := entry.TopicLine(); topic != "" {
					highlightedText(topic, query, design.FontCaption, palette.OnSurfaceVariant).
						Style(s.SingleLine(true), s.Grow(1))
				} else {
					ui.Spacer()
				}
				if entry.Minutes > 0 {
					components.IconText(icon.Clock, utils.FormatMinutes(entry.Minutes), design.FontCaption, palette.OnSurfaceVariant)
				}
				if writtenAt := utils.FormatClock(entry.CreatedAt); writtenAt != "" {
					ui.Text(writtenAt).
						Style(s.FontSize(design.FontCaption), s.TextColor(palette.OnSurfaceVariant), s.SingleLine(true))
				}
				components.IconButton("edit-entry-"+entry.ID, locales.StudyEditEntry(), icon.Pen, func() {
					service.OpenEditor(entry.Date, entry.ID)
				})
			})

			if len(entry.Points) > 0 {
				ui.Column().Style(s.Gap(5)).Children(func() {
					for _, point := range entry.Points {
						pointRow(service, entry.ID, point, query)
					}
				})
			}

			if note := strings.TrimSpace(entry.Note); note != "" {
				ui.Column().Style(
					s.Padding(8, 10), s.Radius(design.RadiusXS),
					s.Background(palette.SurfaceContainerLowest.Alpha(0.55)),
				).Children(func() {
					highlightedText(note, query, design.FontSmall, palette.OnSurfaceVariant).
						Style(s.LineHeight(1.55), s.Grow(1))
				})
			}
		})
	})
}

// pointRow 构建一条要点：勾选框加可换行的文字。
//
// 参数 service 是学记服务；entryID 是所属记录 ID；point 是要点；query 是
// 当前搜索词。勾选框绑定一个本地信号，用户勾选后立即经服务落库；已复习的
// 要点文字变浅并划掉。
func pointRow(service *Service, entryID string, point Point, query string) {
	palette := design.PaletteOf()
	done := ui.NewSignal(point.Done)
	ui.Watch(done.Get, func(checked, _ bool) {
		service.SetPointDone(entryID, point.ID, checked)
	})

	components.CheckboxRow("pt-"+point.ID, done, point.Text, func() {
		text := highlightedText(point.Text, query, design.FontBody, palette.OnSurface).
			Style(
				s.LineHeight(1.45),
				s.Grow(1),
				s.TextColor(func() s.Color {
					if done.Get() {
						return palette.OnSurfaceVariant
					}
					return palette.OnSurface
				}),
			)
		text.Style(s.Dynamic(func() s.Attr {
			if done.Get() {
				return s.Strikethrough(true)
			}
			return s.Attr{}
		}))
	})
}
