// Package studylog 实现「学记」功能：一条学习记录由科目、章节、要点与备注组成，
// 界面上按天分组展示。
//
// 这个文件只放数据结构与不依赖数据库、界面的纯本地逻辑。日期字段一律写成
// "2006-01-02" 文本（例如 "2026-11-13"），写入时刻用 time.Time，进库时换算成 unix 秒。
package studylog

import (
	"strings"
	"time"
)

// Entry 是一条学记：某科目某个章节下记住的若干要点。
type Entry struct {
	// ID 是随机十六进制主键；保存时为空会由仓库生成。
	ID string `json:"id"`
	// Date 是这条记录归属的日期，格式固定为 "2006-01-02"，允许补记别的日期。
	Date string `json:"date"`
	// Subject 是科目，例如「计算机组成原理」；保存时去掉首尾空白后不能为空。
	Subject string `json:"subject"`
	// Chapter 是章，可以为空。
	Chapter string `json:"chapter,omitempty"`
	// Section 是节，可以为空。
	Section string `json:"section,omitempty"`
	// Points 是要点，按数组顺序展示与保存；保存时整体替换旧要点。
	Points []Point `json:"points"`
	// Note 是备注，可以为空。
	Note string `json:"note,omitempty"`
	// Minutes 是学习时长（分钟），0 表示没有填写。
	Minutes int `json:"minutes,omitempty"`
	// CreatedAt 是写入时刻，同一天内按它从早到晚展示；数据库里存 unix 秒。
	CreatedAt time.Time `json:"createdAt"`
}

// Point 是一条学习要点。
type Point struct {
	// ID 是随机十六进制主键；保存时为空会由仓库生成。
	ID string `json:"id"`
	// Text 是要点正文，单行文本。
	Text string `json:"text"`
	// Done 表示这条要点已经复习过。
	Done bool `json:"done,omitempty"`
}

// Day 是按日期分组的一天学记，只是界面用的视图，不是独立的数据库实体。
type Day struct {
	// Date 是这一天的 "2006-01-02"。
	Date string
	// Entries 是这一天的记录，按写入时刻从早到晚排列。
	Entries []Entry
}

// Stats 是学记的总览统计。
type Stats struct {
	// Days 是有记录的天数。
	Days int
	// Entries 是记录总条数。
	Entries int
	// Points 是要点总条数。
	Points int
	// DonePoints 是已复习要点的条数。
	DonePoints int
	// Streak 是连续记录的天数：今天还没写不算断，从昨天往前数。
	Streak int
}

// TopicParts 返回条目的定位路径：先章后节，各自去掉首尾空白，为空的不出现。
//
// 不再兼容旧数据把「章 >> 节」写在一个字段里的格式，章里的 ">>" 按普通文字处理。
func (e Entry) TopicParts() []string {
	chapter := strings.TrimSpace(e.Chapter)
	section := strings.TrimSpace(e.Section)
	parts := make([]string, 0, 2)
	if chapter != "" {
		parts = append(parts, chapter)
	}
	if section != "" {
		parts = append(parts, section)
	}
	return parts
}

// TopicLine 把章、节拼成一行面包屑文本，两段之间用「  ›  」分隔；都为空时返回空字符串。
func (e Entry) TopicLine() string {
	return strings.Join(e.TopicParts(), "  ›  ")
}

// PointCount 返回这条记录的要点条数。
func (e Entry) PointCount() int {
	return len(e.Points)
}

// DonePointCount 返回这条记录里已经复习的要点条数。
func (e Entry) DonePointCount() int {
	done := 0
	for _, point := range e.Points {
		if point.Done {
			done++
		}
	}
	return done
}

// Matches 报告条目是否命中搜索词：大小写不敏感，匹配科目、章、节、备注与要点正文。
//
// 参数 query 是用户输入的搜索词；去掉首尾空白后为空时视为全部命中。
func (e Entry) Matches(query string) bool {
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return true
	}
	fields := []string{e.Subject, e.Chapter, e.Section, e.Note}
	for _, point := range e.Points {
		fields = append(fields, point.Text)
	}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), needle) {
			return true
		}
	}
	return false
}

// HasEntries 报告这一天有没有学习记录。
func (d Day) HasEntries() bool {
	return len(d.Entries) > 0
}

// PointCount 返回这一天所有记录的要点总条数。
func (d Day) PointCount() int {
	points := 0
	for _, entry := range d.Entries {
		points += entry.PointCount()
	}
	return points
}

// DonePointCount 返回这一天所有记录里已复习要点的总条数。
func (d Day) DonePointCount() int {
	done := 0
	for _, entry := range d.Entries {
		done += entry.DonePointCount()
	}
	return done
}

// EntryByID 按 ID 找这一天的某条记录，返回它在 Entries 里的下标；找不到返回 -1。
//
// 参数 id 是要找的记录 ID。
func (d Day) EntryByID(id string) int {
	for index := range d.Entries {
		if d.Entries[index].ID == id {
			return index
		}
	}
	return -1
}

// VisibleEntries 返回这一天在当前筛选下要显示的记录。
//
// 参数 subject 是选中的科目，空字符串表示不限科目；query 是搜索词，空字符串表示不搜索。
// 两者都为空时直接返回全部记录（原切片），否则返回只含命中记录的新切片。
func (d Day) VisibleEntries(subject, query string) []Entry {
	needle := strings.TrimSpace(query)
	if subject == "" && needle == "" {
		return d.Entries
	}
	visible := make([]Entry, 0, len(d.Entries))
	for _, entry := range d.Entries {
		if subject != "" && entry.Subject != subject {
			continue
		}
		if !entry.Matches(needle) {
			continue
		}
		visible = append(visible, entry)
	}
	return visible
}

// Normalize 把 nil 切片换成空切片，保证遍历与序列化时不必到处判空。
func (d *Day) Normalize() {
	if d.Entries == nil {
		d.Entries = []Entry{}
	}
	for index := range d.Entries {
		if d.Entries[index].Points == nil {
			d.Entries[index].Points = []Point{}
		}
	}
}

// pointMarkers 是行首会被去掉的列表符号，按顺序检查，只去掉命中的一个。
var pointMarkers = []string{"- ", "* ", "• ", "· "}

// ParsePoints 把多行文本拆成要点：一行一条，去掉首尾空白与行首的列表符号
// 「- 」「* 」「• 」「· 」，空行丢弃。
//
// 参数 text 是编辑器里输入的多行要点。返回的 Point 只有 Text，ID 在保存时生成。
func ParsePoints(text string) []Point {
	points := make([]Point, 0, strings.Count(text, "\n")+1)
	for _, line := range strings.Split(text, "\n") {
		if line = trimPointMarker(line); line != "" {
			points = append(points, Point{Text: line})
		}
	}
	return points
}

// trimPointMarker 去掉一行首尾空白与行首的一个列表符号，再清掉符号后的空白。
//
// 只有符号没有文字的行（例如单独一个「-」）也按空行处理。
// 参数 line 是编辑器里的一行原始文本。
func trimPointMarker(line string) string {
	line = strings.TrimSpace(line)
	for _, marker := range pointMarkers {
		if strings.HasPrefix(line, marker) {
			return strings.TrimSpace(strings.TrimPrefix(line, marker))
		}
	}
	switch line {
	case "-", "*", "•", "·":
		return ""
	}
	return line
}
