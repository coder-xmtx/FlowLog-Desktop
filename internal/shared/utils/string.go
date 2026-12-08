package utils

import "strings"

// FirstLine 取多行文本的第一行，用于列表里的一行摘要。
func FirstLine(text string) string {
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	return strings.TrimSpace(text)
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
