package studylog

import (
	"strings"
	"unicode"

	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// matchWeight 是搜索命中片段的字重，比正文重一档，让命中的字更显眼。
const matchWeight = 600

// highlightSegment 是一段文字，以及它是不是搜索命中的片段。
type highlightSegment struct {
	// Text 是这段原文。
	Text string
	// Match 为真表示这段是命中的片段，需要加琥珀底色。
	Match bool
}

// splitHighlight 把 text 按 query 切成「普通 / 命中」交替的片段。
//
// 命中不重叠，从左到右扫描；query 为空或没有命中时返回整段普通文本。
// 比较按 rune 逐个转小写进行，所以大小写不敏感，也不会切坏中文与 emoji。
// 参数 text 是原文，query 是搜索词（首尾空白会被去掉）。
func splitHighlight(text, query string) []highlightSegment {
	needle := strings.TrimSpace(query)
	if needle == "" || text == "" {
		return []highlightSegment{{Text: text}}
	}

	// 逐 rune 转小写，保证下标与原文一一对应。
	runes := []rune(text)
	lower := make([]rune, len(runes))
	for index, current := range runes {
		lower[index] = unicode.ToLower(current)
	}
	queryRunes := []rune(needle)
	lowerQuery := make([]rune, len(queryRunes))
	for index, current := range queryRunes {
		lowerQuery[index] = unicode.ToLower(current)
	}
	if len(lowerQuery) == 0 || len(lowerQuery) > len(runes) {
		return []highlightSegment{{Text: text}}
	}

	segments := make([]highlightSegment, 0, 4)
	last := 0
	for index := 0; index+len(lowerQuery) <= len(runes); {
		if !runesEqual(lower[index:index+len(lowerQuery)], lowerQuery) {
			index++
			continue
		}
		if last < index {
			segments = append(segments, highlightSegment{Text: string(runes[last:index])})
		}
		segments = append(segments, highlightSegment{
			Text:  string(runes[index : index+len(lowerQuery)]),
			Match: true,
		})
		index += len(lowerQuery)
		last = index
	}
	if last < len(runes) {
		segments = append(segments, highlightSegment{Text: string(runes[last:])})
	}
	if len(segments) == 0 {
		return []highlightSegment{{Text: text}}
	}
	return segments
}

// runesEqual 比较两段 rune 是否相同。
//
// 参数 left 与 right 是待比较的两段 rune。
func runesEqual(left, right []rune) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// highlightSpans 把 text 切成带底色的富文本片段。
//
// 参数 text 是原文，query 是搜索词，palette 提供高亮底色与命中文字色；
// 普通片段不设样式，沿用外层文字样式。
func highlightSpans(text, query string, palette design.Palette) []ui.Span {
	segments := splitHighlight(text, query)
	spans := make([]ui.Span, 0, len(segments))
	for _, segment := range segments {
		span := ui.Span{Text: segment.Text}
		if segment.Match {
			span.Style = s.Of(
				s.Background(palette.Highlight),
				s.TextColor(palette.OnHighlight),
				s.Radius(3),
				s.FontWeight(matchWeight),
			)
		}
		spans = append(spans, span)
	}
	return spans
}

// highlightedText 构建一段可能带搜索高亮的文字。
//
// 没有搜索词、或这段文字没有命中时返回普通 Text（更便宜，排版也完全一致）；
// 命中时返回 Spans，命中的字加琥珀底色。
// 参数 text 是原文，query 是搜索词，size 是字号，color 是文字色。
func highlightedText(text, query string, size float32, color s.Color) ui.Element {
	palette := design.PaletteOf()
	matched := false
	for _, segment := range splitHighlight(text, query) {
		if segment.Match {
			matched = true
			break
		}
	}
	if !matched {
		return ui.Text(text).Style(s.FontSize(size), s.TextColor(color))
	}
	return ui.Spans(highlightSpans(text, query, palette)).
		Style(s.FontSize(size), s.TextColor(color))
}
