// Package journal 实现「随笔」功能：一条随笔由归属日期和一段正文组成，
// 一天可以写多条，与学记、待办互不影响。
//
// 这个文件只放数据结构与纯本地的逻辑，不碰数据库、界面与文案。
package journal

import (
	"sort"
	"time"

	"flowlog-desktop/internal/shared/utils"
)

// Entry 是一条随笔。
type Entry struct {
	// ID 是随机主键，新增时由仓库生成。
	ID string `json:"id"`
	// Date 是这条随笔归属的日期，格式 2006-01-02。
	Date string `json:"date"`
	// Content 是正文，可以有多行。
	Content string `json:"content"`
	// CreatedAt 是写入时刻，用于同一天内按先后排序；数据库里存 unix 秒。
	CreatedAt time.Time `json:"createdAt"`
}

// Summary 返回正文的第一行（去掉首尾空白），用于确认框里的一句话摘要。
func (e Entry) Summary() string {
	return utils.FirstLine(e.Content)
}

// SortEntries 把随笔按界面与数据库统一的顺序原地排序：日期倒序，
// 同一天按写入时刻倒序；日期与写入时刻都相同时保持原有相对顺序。
//
// 参数 entries 是要排序的随笔切片。
func SortEntries(entries []Entry) {
	sort.SliceStable(entries, func(left, right int) bool {
		first, second := entries[left], entries[right]
		if first.Date != second.Date {
			return first.Date > second.Date
		}
		return first.CreatedAt.After(second.CreatedAt)
	})
}
