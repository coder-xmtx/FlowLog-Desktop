package pages

import (
	"strings"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/features/studylog"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Study 是学记页：按日期倒序的记录卡片，右上角写新的一条。
//
// 页头右侧有科目筛选与搜索框；两者可以叠加，卡片里只显示命中的记录，
// 命中的文字用琥珀色标出来。
func Study(a *app.App) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		components.PageHeader(locales.StudyTitle(), func() string {
			if a.HasFilter() {
				return a.FilterSummary()
			}
			return locales.StudyTotalSummary(a.DaysWritten(), a.TotalPoints())
		}, func() {
			subjectSelect(a)
			searchField(a)
			components.FilledButton("study-add", locales.StudyWrite(), icon.Plus, func() {
				a.OpenEditor(a.Today.Peek(), "")
			})
		})

		rows := ui.NewMemoFunc(a.VisibleDays, func(x, y []app.VisibleDay) bool { return false })
		refs := map[string]*ui.Element{}

		ui.ScrollView().Style(s.Grow(1), s.Padding(2, 32, 26), s.Gap(16)).Children(func() {
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				ui.Show(func() bool { return a.HasFilter() }, func() {
					components.EmptyState(icon.Search, locales.StudyNoMatching(),
						locales.StudyTryDifferentKeyword(), locales.StudyClearFilters(), a.ClearFilters)
				}, func() {
					components.EmptyState(icon.Book, locales.StudyNoEntries(),
						locales.StudyRecordHint(), locales.StudyWriteToday(), func() {
							a.OpenEditor(a.Today.Peek(), "")
						})
				})
			}, func() {
				ui.For(rows, func(d app.VisibleDay) string { return d.Date }, func(d app.VisibleDay) {
					ref := &ui.Element{}
					refs[d.Date] = ref
					dayCard(a, d.Date).Ref(ref)
				})
			})
		})

		// 侧边栏日历点了一天：滚到那一天，然后清掉标记。
		ui.Watch(func() string { return a.RevealDate.Get() }, func(date, _ string) {
			if date == "" {
				return
			}
			if el, ok := refs[date]; ok && el.Valid() {
				el.Reveal(el.Bounds())
			}
			a.RevealDate.Set("")
		})
	})
}

// subjectSelect 是页头右侧的科目筛选下拉框。
//
// 选项来自全部记录里出现过的科目，按出现次数从多到少排列；
// 只有存在科目时才显示。
func subjectSelect(a *app.App) {
	all := locales.StudySubjectAll()
	options := ui.NewMemoFunc(func() []string {
		out := make([]string, 0, 8)
		out = append(out, all)
		for _, st := range a.SubjectCounts() {
			out = append(out, st.Name)
		}
		return out
	}, func(x, y []string) bool { return len(x) == len(y) })

	// Select 绑定的是「选中的字符串」；选项里的「全部科目」对应空筛选。
	choice := ui.NewSignal(all)
	ui.Watch(a.SubjectFilter.Get, func(v, _ string) {
		if v == "" {
			choice.Set(all)
			return
		}
		choice.Set(v)
	})

	ui.Show(func() bool { return len(options.Get()) > 1 }, func() {
		ui.Select(choice, options).Key("study-subject").
			Label(locales.StudyFilterBySubject()).
			Style(s.Width(168), s.Height(design.ControlHeight)).
			Tooltip(locales.StudyOnlyOneSubject()).
			OnChange(func() {
				if choice.Peek() == all {
					a.SubjectFilter.Set("")
					return
				}
				a.SubjectFilter.Set(choice.Peek())
			})
	})
}

// searchField 是页头右侧的搜索框，⌘F 把焦点送进来。
func searchField(a *app.App) {
	f := ui.SearchField(a.Query).
		Placeholder(locales.StudySubjectSearchHint()).Key("study-search").
		Label(locales.StudySearch()).Style(s.Width(210), s.Height(design.ControlHeight))
	ui.Watch(func() bool { return a.FocusSearch.Get() }, func(v bool, _ bool) {
		if v {
			f.Focus()
			a.FocusSearch.Set(false)
		}
	})
}

// dayCard 画一天：日期头与若干条学习记录。
//
// 卡片的内容跟着数据变：勾掉一个要点、删掉一条记录，卡片自己重画，
// 滚动位置和卡片本身不变。
func dayCard(a *app.App, date string) ui.Element {
	box := ui.Box()
	box.Children(func() {
		ui.Dynamic(func() {
			p := design.PaletteOf()
			day := a.VisibleDayOf(date)
			rel := utils.RelativeDay(date)
			q := a.Query.Get()
			points := 0
			for _, e := range day.Entries {
				points += len(e.Points)
			}

			ui.Column().Style(
				s.Padding(20, 22), s.Gap(14), s.Radius(design.RadiusMD),
				s.Background(cardSurface()),
				s.Shadow(
					s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(23, 32, 74, 0.04)},
					s.BoxShadow{Y: 6, Blur: 16, Color: s.RGBA(23, 32, 74, 0.05)},
				),
			).Children(func() {
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text(utils.DisplayDate(date)).Style(
						s.FontSize(design.FontHeading), s.FontWeight(600), s.SingleLine(true), s.TextColor(p.OnSurface))
					ui.Text(utils.Weekday(utils.MustDate(date))).Style(
						s.FontSize(design.FontSmall), s.TextColor(p.OnSurfaceVariant))
					if rel != "" {
						components.Chip(rel, components.TonePrimary)
					}
					if points > 0 {
						text := locales.StudyPointsCount(points)
						if done := day.Day.DonePoints(); done > 0 {
							text += locales.StudyReviewCount(done)
						}
						ui.Text(text).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
					}
					ui.Spacer()
					// 删除整天：悬停在卡片上时浮现。
					components.IconButton("del-"+date, locales.StudyDeleteDayEntries(), icon.Trash, func() {
						a.AskDeleteDay(date)
					})
				})

				if len(day.Entries) == 0 {
					ui.Text(locales.StudyNoEntriesForDay()).Style(
						s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.Padding(2, 0))
					return
				}

				for n, e := range day.Entries {
					if n > 0 {
						components.Divider()
					}
					entryBlock(a, date, e, q)
				}
			})
		})
	})
	return box
}

// entryBlock 是一条学习记录：科目、章节路径、要点清单、备注。
//
// 有搜索词时，命中的文字带琥珀底色。
func entryBlock(a *app.App, date string, e studylog.Entry, q string) {
	p := design.PaletteOf()

	ui.Column().Key("entry-"+e.ID).Style(s.Gap(9), s.Hover(s.Padding(2))).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			components.Chip(e.Subject, components.TonePrimary)

			if topic := studylog.TopicLine(e); topic != "" {
				highlightedText(topic, q, design.FontSmall, p.OnSurfaceVariant).
					Style(s.SingleLine(true), s.Grow(1))
			} else {
				ui.Spacer()
			}

			if e.Minutes > 0 {
				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Clock).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
					ui.Text(utils.FormatMinutes(e.Minutes)).Style(
						s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
				})
			}
			if e.At != "" {
				ui.Text(e.At).Style(s.FontSize(design.FontCaption), s.TextColor(p.OnSurfaceVariant))
			}

			components.IconButton("edit-entry-"+e.ID, locales.StudyEditEntry(), icon.Pen, func() {
				a.OpenEditor(date, e.ID)
			})
		})

		if len(e.Points) > 0 {
			ui.Column().Style(s.Gap(6), s.Padding(0, 2)).Children(func() {
				for _, pt := range e.Points {
					pointRow(a, date, e.ID, pt, q)
				}
			})
		}

		if strings.TrimSpace(e.Note) != "" {
			// 备注放在一块浅色容器里，和要点分开，读起来更轻。
			ui.Row().Style(
				s.Gap(10), s.Padding(10, 12), s.Radius(design.RadiusSM),
				s.Background(s.LightDark(design.Light().SurfaceContainer, design.Dark().SurfaceContainerHigh)),
			).Children(func() {
				highlightedText(e.Note, q, design.FontBody, p.OnSurfaceVariant).
					Style(s.LineHeight(1.55), s.Grow(1))
			})
		}
	})
}

// pointRow 是一条要点：勾上表示已经复习。
//
// 勾选写进 studylog，再落库。
func pointRow(a *app.App, date, entryID string, pt studylog.Point, q string) {
	p := design.PaletteOf()

	ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
		done := ui.NewSignal(pt.Done)
		ui.Watch(done.Get, func(v bool, _ bool) {
			a.SetPointDone(date, entryID, pt.ID, v)
		})
		cb := components.Checkbox("pt-"+pt.ID, done, pt.Text).Tooltip(locales.StudyMarkReviewed())
		cb.Style(s.Margin(components.CheckboxOffset(), 0, 0, 0))

		color := func() s.Color {
			if done.Get() {
				return p.OnSurfaceVariant
			}
			return p.OnSurface
		}
		text := highlightedText(pt.Text, q, design.FontBody, p.OnSurface).
			Style(s.LineHeight(1.45), s.Grow(1), s.TextColor(color))
		text.Style(s.Dynamic(func() s.Attr {
			if done.Get() {
				return s.Strikethrough(true)
			}
			return s.Attr{}
		}))
	})
}
