package journal

import (
	"testing"
	"time"
)

// TestEntrySummary 覆盖摘要取正文第一行并去掉首尾空白的行为。
func TestEntrySummary(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{name: "单行", content: "今天读完一章", want: "今天读完一章"},
		{name: "多行取第一行", content: "第一行\n第二行", want: "第一行"},
		{name: "第一行首尾空白", content: "  第一行  \n第二行", want: "第一行"},
		{name: "第一行为空", content: "\n第二行", want: ""},
		{name: "空内容", content: "", want: ""},
		{name: "首尾空白", content: "   ", want: ""},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := Entry{Content: testCase.content}.Summary()
			if got != testCase.want {
				t.Fatalf("Summary(%q) = %q，想要 %q", testCase.content, got, testCase.want)
			}
		})
	}
}

// TestSortEntries 覆盖日期倒序、同一天按写入时刻倒序以及相同时保持原顺序。
func TestSortEntries(t *testing.T) {
	base := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	entries := []Entry{
		{ID: "old-day-late", Date: "2026-12-10", CreatedAt: base.Add(time.Hour)},
		{ID: "new-day-early", Date: "2026-12-11", CreatedAt: base},
		{ID: "old-day-early", Date: "2026-12-10", CreatedAt: base},
		{ID: "new-day-late", Date: "2026-12-11", CreatedAt: base.Add(2 * time.Hour)},
		{ID: "tie-first", Date: "2026-12-09", CreatedAt: base},
		{ID: "tie-second", Date: "2026-12-09", CreatedAt: base},
	}

	SortEntries(entries)

	wantIDs := []string{
		"new-day-late", "new-day-early", // 12 月 11 日：晚的在前
		"old-day-late", "old-day-early", // 12 月 10 日：晚的在前
		"tie-first", "tie-second", // 日期与时刻都相同：保持原顺序
	}
	for index, wantID := range wantIDs {
		if entries[index].ID != wantID {
			t.Fatalf("排序后第 %d 条是 %q，想要 %q：%+v", index, entries[index].ID, wantID, entries)
		}
	}
}

// TestSortEntriesEmpty 确认空切片与 nil 切片排序不会 panic。
func TestSortEntriesEmpty(t *testing.T) {
	SortEntries(nil)
	SortEntries([]Entry{})
}
