package journal

import (
	"slices"
	"strings"
	"unicode"

	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Page 构建随笔页：页头（标题、搜索、写随笔按钮）、按日期倒序的随笔卡片，
// 以及页面末尾从底部滑入的编辑器弹层。
//
// 参数 service 是随笔服务，页面只通过它的公开信号与方法工作。
func Page(service *Service) ui.Element {
	return ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		components.PageHeader(
			locales.JournalTitle(),
			func() string { return pageSubtitle(service) },
			func() { pageActions(service) },
		)
		pageBody(service)
		editorSheet(service)
	})
}

// pageSubtitle 返回页头副标题：搜索时显示命中条数，否则显示随笔总数。
//
// 参数 service 是随笔服务；它在绑定里被调用，会跟着搜索词与列表变化。
func pageSubtitle(service *Service) string {
	query := strings.TrimSpace(service.Query().Get())
	if query != "" {
		return locales.JournalSearchCount(query, len(service.Filtered()))
	}
	return locales.JournalCount(service.Count())
}

// pageActions 构建页头右侧的操作：搜索框与写随笔按钮。
//
// 参数 service 是随笔服务。
func pageActions(service *Service) {
	ui.SearchField(service.Query()).
		Placeholder(locales.JournalSearchHint()).
		Key("journal-search").
		Label(locales.JournalSearch()).
		Style(s.Width(220), s.Height(design.ControlHeight))
	components.FilledButton("journal-add", locales.JournalWrite(), icon.Pen, func() {
		service.OpenEditor("", "")
	})
}

// pageBody 构建随笔列表：没有随笔或没有命中时显示空状态，否则显示可滚动的卡片列表。
//
// 参数 service 是随笔服务。
func pageBody(service *Service) {
	// 切片不能用 == 比较：按条目的字段判断筛选结果有没有变，避免无谓重画。
	filtered := ui.NewMemoFunc(service.Filtered, func(first, second []Entry) bool {
		return slices.Equal(first, second)
	})
	searching := func() bool { return strings.TrimSpace(service.Query().Get()) != "" }

	ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
		emptyState(searching,
			func() { service.Query().Set("") },
			func() { service.OpenEditor("", "") },
		)
	}, func() {
		ui.ScrollView().
			Style(s.Grow(1), s.Padding(2, 32, 26), s.Gap(14)).
			Children(func() {
				ui.For(filtered, func(entry Entry) string { return entry.ID }, func(entry Entry) {
					entryCard(service, entry)
				})
			})
	})
}

// emptyState 构建空列表的引导：搜索没有命中与还没有随笔是两种不同的说明。
//
// 参数 searching 报告当前是否在搜索，clearSearch 清空搜索词，writeFirst 打开编辑器。
func emptyState(searching func() bool, clearSearch, writeFirst func()) {
	ui.Box().Style(
		s.Grow(1), s.Width(s.Fill),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Show(searching, func() {
			components.EmptyState(icon.Search, locales.JournalNoMatching(),
				locales.JournalTryDifferentKeyword(), locales.SearchClear(), clearSearch)
		}, func() {
			components.EmptyState(icon.Journal, locales.JournalNoEntries(),
				locales.JournalWriteHint(), locales.JournalWriteFirst(), writeFirst)
		})
	})
}

// entryCard 构建一条随笔卡片：日期头、悬停时出现的编辑与删除按钮，以及正文。
//
// 参数 service 是随笔服务，entry 是这条随笔。
func entryCard(service *Service, entry Entry) {
	palette := design.PaletteOf()
	hovered := ui.NewSignal(false)
	relativeDay := utils.RelativeDay(entry.Date)
	clockText := utils.FormatClock(entry.CreatedAt)

	// 随笔卡片也采用“左侧色条 + 右侧内容”的层次：日期是眉标，正文是主体。
	card := ui.Row().Key("journal-entry-"+entry.ID).Style(
		s.Align(s.Stretch), s.Gap(12), s.Padding(18),
		s.Radius(design.RadiusMD),
		s.Background(design.CardSurface()), design.CardShadow(),
	)
	card.OnHover(func(hovering bool) { hovered.Set(hovering) })

	card.Children(func() {
		ui.Box().Style(
			s.Width(3), s.Radius(2), s.Background(palette.Secondary.Alpha(0.55)),
		)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(utils.DisplayDate(entry.Date)).Style(
					s.FontSize(design.FontLead), s.FontWeight(600),
					s.SingleLine(true), s.TextColor(palette.OnSurface),
				)
				ui.Text(utils.Weekday(utils.MustDate(entry.Date))).Style(
					s.FontSize(design.FontCaption), s.SingleLine(true),
					s.TextColor(palette.OnSurfaceVariant),
				)
				if relativeDay != "" {
					components.Chip(relativeDay, components.ToneSecondary)
				}
				ui.Spacer()
				if clockText != "" {
					ui.Text(clockText).Style(
						s.FontSize(design.FontCaption), s.SingleLine(true),
						s.TextColor(palette.OnSurfaceVariant),
					)
				}
				hoveringButton(components.IconButton(
					"journal-edit-"+entry.ID, locales.JournalEditEntry(), icon.Pen,
					func() { service.OpenEditor(entry.Date, entry.ID) },
				), hovered)
				hoveringButton(components.IconButton(
					"journal-delete-"+entry.ID, locales.JournalDelete(), icon.Trash,
					func() { service.AskDelete(entry.ID) },
				), hovered)
			})

			ui.Spans(func() []ui.Span {
				return highlightSpans(entry.Content, service.Query().Get(), palette)
			}).Style(
				s.FontSize(design.FontBody), s.TextColor(palette.OnSurface),
				s.LineHeight(1.7),
			)
		})
	})
}

// hoveringButton 让卡片上的操作按钮始终占着位置，只在卡片悬停时显示并接受输入。
//
// 参数 action 是操作按钮，hovered 是卡片的悬停状态。按钮一直存在，所以悬停
// 不会改变布局；隐藏时用透明度消失，并忽略鼠标与键盘，免得点到看不见的按钮。
func hoveringButton(action ui.Element, hovered *ui.Signal[bool]) {
	action.IgnoreInput(func() bool {
		return !hovered.Get()
	}).Style(s.Opacity(func() float32 {
		if hovered.Get() {
			return 1
		}
		return 0
	}))
}

// highlightSpans 把正文按搜索词切成普通与命中的富文本片段，命中的片段加底色。
//
// 参数 text 是正文，query 是搜索词（去掉首尾空白，大小写不敏感，命中不重叠），
// palette 提供高亮配色。搜索词为空或没有命中时，整段按普通文本返回。
func highlightSpans(text, query string, palette design.Palette) []ui.Span {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" || text == "" {
		return []ui.Span{{Text: text}}
	}

	runes := []rune(text)
	queryRunes := []rune(trimmed)
	lowerQuery := make([]rune, len(queryRunes))
	for index, char := range queryRunes {
		lowerQuery[index] = unicode.ToLower(char)
	}
	if len(lowerQuery) == 0 || len(lowerQuery) > len(runes) {
		return []ui.Span{{Text: text}}
	}

	matchStyle := s.Of(
		s.Background(palette.Highlight),
		s.TextColor(palette.OnHighlight),
		s.Radius(3),
		s.FontWeight(600),
	)
	spans := make([]ui.Span, 0, 4)
	last := 0
	for index := 0; index+len(lowerQuery) <= len(runes); {
		if !runesFoldEqual(runes[index:index+len(lowerQuery)], lowerQuery) {
			index++
			continue
		}
		if last < index {
			spans = append(spans, ui.Span{Text: string(runes[last:index])})
		}
		spans = append(spans, ui.Span{Text: string(runes[index : index+len(lowerQuery)]), Style: matchStyle})
		index += len(lowerQuery)
		last = index
	}
	if last < len(runes) {
		spans = append(spans, ui.Span{Text: string(runes[last:])})
	}
	if len(spans) == 0 {
		return []ui.Span{{Text: text}}
	}
	return spans
}

// runesFoldEqual 报告一段原文是否与已转小写的搜索词逐字相同。
//
// 参数 text 是原文切片，lowerQuery 是搜索词切片（都已转成小写）。
func runesFoldEqual(text, lowerQuery []rune) bool {
	if len(text) != len(lowerQuery) {
		return false
	}
	for index, char := range text {
		if unicode.ToLower(char) != lowerQuery[index] {
			return false
		}
	}
	return true
}
