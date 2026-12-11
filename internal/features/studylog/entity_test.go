package studylog

import (
	"reflect"
	"testing"
)

// TestEntryTopicParts 覆盖 TopicParts 的章、节组合、空白清理与旧格式处理。
func TestEntryTopicParts(t *testing.T) {
	tests := []struct {
		name  string
		entry Entry
		want  []string
	}{
		{name: "都为空", entry: Entry{}, want: []string{}},
		{name: "只有章", entry: Entry{Chapter: "第 4 章 存储系统"}, want: []string{"第 4 章 存储系统"}},
		{name: "只有节", entry: Entry{Section: "第 8 节 虚拟存储器"}, want: []string{"第 8 节 虚拟存储器"}},
		{name: "章与节", entry: Entry{Chapter: "第 4 章", Section: "第 8 节"}, want: []string{"第 4 章", "第 8 节"}},
		{
			name:  "去掉首尾空白",
			entry: Entry{Chapter: "  第 4 章 ", Section: "\t第 8 节 "},
			want:  []string{"第 4 章", "第 8 节"},
		},
		{
			name:  "不再拆分旧式 >>",
			entry: Entry{Chapter: "第 4 章 >> 存储系统"},
			want:  []string{"第 4 章 >> 存储系统"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.entry.TopicParts()
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("TopicParts() = %#v，期望 %#v", got, test.want)
			}
		})
	}
}

// TestEntryTopicLine 覆盖章、节拼成面包屑文本的结果。
func TestEntryTopicLine(t *testing.T) {
	tests := []struct {
		name  string
		entry Entry
		want  string
	}{
		{name: "都为空", entry: Entry{}, want: ""},
		{name: "只有章", entry: Entry{Chapter: "第 4 章"}, want: "第 4 章"},
		{
			name:  "章与节",
			entry: Entry{Chapter: "第 4 章", Section: "第 8 节"},
			want:  "第 4 章  ›  第 8 节",
		},
		{
			name:  "空白不参与拼接",
			entry: Entry{Chapter: " 第 4 章 ", Section: " "},
			want:  "第 4 章",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.entry.TopicLine(); got != test.want {
				t.Errorf("TopicLine() = %q，期望 %q", got, test.want)
			}
		})
	}
}

// TestEntryPointCounts 覆盖单条记录与一整天的要点计数。
func TestEntryPointCounts(t *testing.T) {
	entry := Entry{Points: []Point{
		{Text: "已复习的要点", Done: true},
		{Text: "还没复习的要点"},
		{Text: "另一条已复习的要点", Done: true},
	}}
	if got, want := entry.PointCount(), 3; got != want {
		t.Errorf("Entry.PointCount() = %d，期望 %d", got, want)
	}
	if got, want := entry.DonePointCount(), 2; got != want {
		t.Errorf("Entry.DonePointCount() = %d，期望 %d", got, want)
	}
	if got, want := (Entry{}).PointCount(), 0; got != want {
		t.Errorf("空记录 PointCount() = %d，期望 %d", got, want)
	}

	day := Day{Entries: []Entry{
		{Points: []Point{{Done: true}, {}}},
		{Points: []Point{{Done: true}, {Done: true}, {}}},
	}}
	if got, want := day.PointCount(), 5; got != want {
		t.Errorf("Day.PointCount() = %d，期望 %d", got, want)
	}
	if got, want := day.DonePointCount(), 3; got != want {
		t.Errorf("Day.DonePointCount() = %d，期望 %d", got, want)
	}
}

// TestDayHasEntriesAndEntryByID 覆盖空日期判断与按 ID 查下标。
func TestDayHasEntriesAndEntryByID(t *testing.T) {
	empty := Day{Date: "2026-11-13"}
	if empty.HasEntries() {
		t.Error("空 Day.HasEntries() = true，期望 false")
	}
	if got, want := empty.EntryByID("missing"), -1; got != want {
		t.Errorf("空 Day.EntryByID() = %d，期望 %d", got, want)
	}

	day := Day{Date: "2026-11-13", Entries: []Entry{
		{ID: "first"},
		{ID: "second"},
	}}
	if !day.HasEntries() {
		t.Error("有记录的 Day.HasEntries() = false，期望 true")
	}
	for id, want := range map[string]int{"first": 0, "second": 1, "missing": -1} {
		if got := day.EntryByID(id); got != want {
			t.Errorf("EntryByID(%q) = %d，期望 %d", id, got, want)
		}
	}
}

// TestDayNormalize 覆盖 Normalize 把 nil 切片换成空切片的行为。
func TestDayNormalize(t *testing.T) {
	day := Day{}
	day.Normalize()
	if day.Entries == nil {
		t.Error("Normalize() 后 Entries 仍为 nil，期望空切片")
	}

	day = Day{Entries: []Entry{{}, {ID: "entry", Points: []Point{{ID: "point"}}}}}
	day.Normalize()
	if day.Entries[0].Points == nil {
		t.Error("Normalize() 后空记录的 Points 仍为 nil，期望空切片")
	}
	if got, want := len(day.Entries[1].Points), 1; got != want {
		t.Errorf("Normalize() 改动了非空要点，长度 = %d，期望 %d", got, want)
	}
}

// TestParsePoints 覆盖多行要点拆分、列表符号清理与空行丢弃。
func TestParsePoints(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{name: "空字符串", input: "", want: []string{}},
		{name: "只有空白行", input: " \n\t\n  \n", want: []string{}},
		{
			name:  "四种列表符号",
			input: "- 页式虚拟存储器的地址映射\n* 页表的结构与访问流程\n• 快表\n· 缺页中断",
			want: []string{
				"页式虚拟存储器的地址映射",
				"页表的结构与访问流程",
				"快表",
				"缺页中断",
			},
		},
		{
			name:  "普通行与首尾空白",
			input: "  普通一行  \n\t另一行\t",
			want:  []string{"普通一行", "另一行"},
		},
		{
			name:  "符号后多个空格",
			input: "-   缩进后的要点",
			want:  []string{"缩进后的要点"},
		},
		{
			name:  "CRLF 换行",
			input: "第一行\r\n第二行\r\n",
			want:  []string{"第一行", "第二行"},
		},
		{
			name:  "只有符号没有文字",
			input: "- \n* \n",
			want:  []string{},
		},
		{
			name:  "保留正文里的 >> 与符号",
			input: "第 4 章 >> 存储系统\n- 行首符号去掉，正文里的 - 保留",
			want:  []string{"第 4 章 >> 存储系统", "行首符号去掉，正文里的 - 保留"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			points := ParsePoints(test.input)
			texts := make([]string, 0, len(points))
			for _, point := range points {
				texts = append(texts, point.Text)
				if point.ID != "" {
					t.Errorf("ParsePoints() 不应生成 ID，得到 %q", point.ID)
				}
				if point.Done {
					t.Errorf("ParsePoints() 生成的要点不应是已复习状态: %q", point.Text)
				}
			}
			if !reflect.DeepEqual(texts, test.want) {
				t.Errorf("ParsePoints() 文本 = %#v，期望 %#v", texts, test.want)
			}
		})
	}
}

// TestEntryMatches 覆盖搜索词的大小写不敏感匹配范围。
func TestEntryMatches(t *testing.T) {
	entry := Entry{
		Subject: "计算机组成原理",
		Chapter: "第 4 章 存储系统",
		Section: "第 8 节 虚拟存储器",
		Note:    "cache line 的地址映射",
		Points:  []Point{{Text: "页式虚拟存储器的地址映射"}, {Text: "TLB hit ratio"}},
	}
	tests := []struct {
		name  string
		query string
		want  bool
	}{
		{name: "空搜索词命中全部", query: "   ", want: true},
		{name: "命中科目", query: "组成原理", want: true},
		{name: "命中章", query: "存储系统", want: true},
		{name: "命中节", query: "虚拟存储器", want: true},
		{name: "命中备注且大小写不敏感", query: "CACHE LINE", want: true},
		{name: "命中要点正文", query: "tlb", want: true},
		{name: "没有命中", query: "操作系统", want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := entry.Matches(test.query); got != test.want {
				t.Errorf("Matches(%q) = %v，期望 %v", test.query, got, test.want)
			}
		})
	}
}

// TestDayVisibleEntries 覆盖科目筛选与搜索词的组合过滤。
func TestDayVisibleEntries(t *testing.T) {
	day := Day{Date: "2026-11-13", Entries: []Entry{
		{ID: "math", Subject: "数学", Chapter: "线性代数", Points: []Point{{Text: "特征值与特征向量"}}},
		{ID: "english", Subject: "英语", Note: "read chapter 3", Points: []Point{{Text: "Vocabulary"}}},
		{ID: "probability", Subject: "数学", Section: "概率论", Note: "大数定律"},
	}}

	tests := []struct {
		name    string
		subject string
		query   string
		want    []string
	}{
		{name: "没有筛选时返回全部", subject: "", query: "", want: []string{"math", "english", "probability"}},
		{name: "只按科目筛选", subject: "数学", query: "", want: []string{"math", "probability"}},
		{name: "只按搜索词筛选", subject: "", query: "线性代数", want: []string{"math"}},
		{name: "搜索词大小写不敏感", subject: "", query: "CHAPTER", want: []string{"english"}},
		{name: "搜索备注", subject: "", query: "大数", want: []string{"probability"}},
		{name: "科目与搜索词同时生效", subject: "数学", query: "概率", want: []string{"probability"}},
		{name: "科目与搜索词冲突时为空", subject: "英语", query: "概率", want: []string{}},
		{name: "没有命中时为空", subject: "", query: "操作系统", want: []string{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entries := day.VisibleEntries(test.subject, test.query)
			ids := make([]string, 0, len(entries))
			for _, entry := range entries {
				ids = append(ids, entry.ID)
			}
			if !reflect.DeepEqual(ids, test.want) {
				t.Errorf("VisibleEntries(%q, %q) = %#v，期望 %#v", test.subject, test.query, ids, test.want)
			}
			if entries == nil {
				t.Error("VisibleEntries() 返回 nil，期望空切片或原切片")
			}
		})
	}
}
