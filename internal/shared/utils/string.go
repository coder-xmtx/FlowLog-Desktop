package utils

import (
	"strings"
	"unicode"
)

// FirstLine 取多行文本的第一行，用于列表里的一行摘要。
func FirstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	return strings.TrimSpace(text)
}

// WordCount 统计 Markdown 文本的字数与字符数。
//
// 中文没有空格分词，所以按“一个字算一个词”的直觉统计：连续的 CJK 字符
// 每个都算一个词，连续的西文字母/数字算一个词。
// 参数 text 是原文；返回 words（词数）与 runes（字符数，不含换行）。
func WordCount(text string) (words, runes int) {
	inWord := false
	for _, r := range text {
		if r == '\n' || r == '\r' {
			inWord = false
			continue
		}
		runes++
		if isCJK(r) {
			words++
			inWord = false
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				words++
			}
			inWord = true
			continue
		}
		inWord = false
	}
	return words, runes
}

// isCJK 报告一个字符是不是中日韩文字。
func isCJK(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}

// QueryHit 报告 text 里有没有 query（大小写不敏感）。
//
// 用于「这条记录要不要显示」的判断；高亮切分在界面层做。
func QueryHit(text, query string) bool {
	q := strings.TrimSpace(query)
	if q == "" {
		return false
	}
	return strings.Contains(strings.ToLower(text), strings.ToLower(q))
}
