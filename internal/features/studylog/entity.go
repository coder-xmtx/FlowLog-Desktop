package studylog

import "strings"

// Day 是一天的学记，只包含学习记录。
type Day struct {
	Date    string  `json:"date"`
	Entries []Entry `json:"entries"`
}

// Entry 是一条学习记录：某科目某个章节下记住的若干要点。
type Entry struct {
	ID      string  `json:"id"`
	Subject string  `json:"subject"`
	Chapter string  `json:"chapter,omitempty"`
	Section string  `json:"section,omitempty"`
	Points  []Point `json:"points"`
	Note    string  `json:"note,omitempty"`
	Minutes int     `json:"minutes,omitempty"`
	// At 是写入时刻的 "15:04"，用于同一天内的先后展示。
	At string `json:"at,omitempty"`
}

// Point 是一条学习要点。
type Point struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Done 表示这条要点已经复习。
	Done bool `json:"done,omitempty"`
}

// HasEntries 报告这一天有没有学习记录。
func (d Day) HasEntries() bool { return len(d.Entries) > 0 }

// PointCount 返回所有学习要点的条数。
func (d Day) PointCount() int {
	n := 0
	for _, e := range d.Entries {
		n += len(e.Points)
	}
	return n
}

// DonePoints 返回已复习要点的条数。
func (d Day) DonePoints() int {
	n := 0
	for _, e := range d.Entries {
		for _, p := range e.Points {
			if p.Done {
				n++
			}
		}
	}
	return n
}

// EntryByID 按 ID 找条目，返回下标，找不到为 -1。
func (d Day) EntryByID(id string) int {
	for i, e := range d.Entries {
		if e.ID == id {
			return i
		}
	}
	return -1
}

// Normalize 清空 nil 切片，保证序列化与遍历时不必到处判空。
func (d *Day) Normalize() {
	if d.Entries == nil {
		d.Entries = []Entry{}
	}
	for i := range d.Entries {
		if d.Entries[i].Points == nil {
			d.Entries[i].Points = []Point{}
		}
	}
}

// TopicParts 返回条目的定位路径：章、节，各自非空才出现。
//
// 老数据里可能把「章 >> 节」写在一个字段里，这里顺带兼容。
func (e Entry) TopicParts() []string {
	chapter, section := strings.TrimSpace(e.Chapter), strings.TrimSpace(e.Section)
	if section == "" && strings.Contains(chapter, ">>") {
		return trimAll(strings.Split(chapter, ">>"))
	}
	out := make([]string, 0, 2)
	if chapter != "" {
		out = append(out, chapter)
	}
	if section != "" {
		out = append(out, section)
	}
	return out
}

// TopicLine 把章、节拼成一行面包屑文本。
func TopicLine(e Entry) string {
	return strings.Join(e.TopicParts(), "  >>  ")
}

// trimAll 去掉每一段的首尾空白，并丢掉空段。
func trimAll(parts []string) []string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
