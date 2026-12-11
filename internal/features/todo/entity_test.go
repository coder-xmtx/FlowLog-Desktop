package todo

import (
	"slices"
	"testing"
	"time"
)

// testToday 是测试里统一使用的“今天”。
const testToday = "2026-12-11"

// moment 返回 testToday 当天的一个时刻，minute 是分钟数。
//
// 参数 minute 是当天的第几分钟，用来构造可比较的创建时间。
func moment(minute int) time.Time {
	return time.Date(2026, 12, 11, 9, minute, 0, 0, time.Local)
}

// idsOf 取出待办列表的 ID，便于断言顺序。
func idsOf(items []Todo) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

// TestPriority 覆盖重要级的解析、合法性与文本表示。
func TestPriority(t *testing.T) {
	parseCases := []struct {
		text string
		want Priority
	}{
		{"", PriorityNone},
		{"none", PriorityNone},
		{"NONE", PriorityNone},
		{"low", PriorityLow},
		{" Low ", PriorityLow},
		{"medium", PriorityMedium},
		{"Medium", PriorityMedium},
		{"high", PriorityHigh},
		{"HIGH", PriorityHigh},
		{"urgent", PriorityNone},
	}
	for _, testCase := range parseCases {
		if got := ParsePriority(testCase.text); got != testCase.want {
			t.Errorf("ParsePriority(%q) = %v，想要 %v", testCase.text, got, testCase.want)
		}
	}

	for priority := Priority(-1); priority <= PriorityHigh+1; priority++ {
		want := priority >= PriorityNone && priority <= PriorityHigh
		if got := priority.Valid(); got != want {
			t.Errorf("Priority(%d).Valid() = %v，想要 %v", priority, got, want)
		}
	}

	stringCases := []struct {
		priority Priority
		want     string
	}{
		{PriorityNone, "none"},
		{PriorityLow, "low"},
		{PriorityMedium, "medium"},
		{PriorityHigh, "high"},
		{Priority(9), "none"},
	}
	for _, testCase := range stringCases {
		if got := testCase.priority.String(); got != testCase.want {
			t.Errorf("Priority(%d).String() = %q，想要 %q", testCase.priority, got, testCase.want)
		}
	}
	// 规范名要能被 ParsePriority 解析回原值。
	for _, priority := range []Priority{PriorityNone, PriorityLow, PriorityMedium, PriorityHigh} {
		if got := ParsePriority(priority.String()); got != priority {
			t.Errorf("ParsePriority(%q) = %v，想要 %v", priority.String(), got, priority)
		}
	}
}

// TestDueStateOf 覆盖截止状态：无日期、过期、今天、明天、以后与非法输入。
func TestDueStateOf(t *testing.T) {
	cases := []struct {
		name  string
		dueOn string
		today string
		want  DueState
	}{
		{"没有截止日期", "", testToday, DueNone},
		{"截止日期非法", "2026-13-01", testToday, DueNone},
		{"昨天到期", "2026-12-10", testToday, DueOverdue},
		{"很早以前到期", "2026-01-01", testToday, DueOverdue},
		{"今天到期", "2026-12-11", testToday, DueToday},
		{"明天到期", "2026-12-12", testToday, DueTomorrow},
		{"后天到期", "2026-12-13", testToday, DueLater},
		{"明年到期", "2027-01-01", testToday, DueLater},
		{"跨年时明天到期", "2027-01-01", "2026-12-31", DueTomorrow},
		{"今天是非法日期", "2026-12-11", "不是日期", DueNone},
		{"今天为空", "2026-12-11", "", DueNone},
	}
	for _, testCase := range cases {
		item := Todo{DueOn: testCase.dueOn}
		if got := item.DueStateOf(testCase.today); got != testCase.want {
			t.Errorf("%s：DueStateOf(%q, %q) = %v，想要 %v",
				testCase.name, testCase.dueOn, testCase.today, got, testCase.want)
		}
	}
}

// TestSort 覆盖排序：未完成在前、重要级、截止日期、创建时间倒序。
func TestSort(t *testing.T) {
	items := []Todo{
		{ID: "done-high", Done: true, Priority: PriorityHigh, DueOn: "2026-12-01", CreatedAt: moment(11)},
		{ID: "none-open", Priority: PriorityNone, CreatedAt: moment(10)},
		{ID: "high-late", Priority: PriorityHigh, DueOn: "2026-12-20", CreatedAt: moment(9)},
		{ID: "high-early-new", Priority: PriorityHigh, DueOn: "2026-12-12", CreatedAt: moment(8)},
		{ID: "medium-nodue", Priority: PriorityMedium, CreatedAt: moment(7)},
		{ID: "high-nodue", Priority: PriorityHigh, CreatedAt: moment(6)},
		{ID: "high-early-old", Priority: PriorityHigh, DueOn: "2026-12-12", CreatedAt: moment(5)},
	}
	Sort(items)
	want := []string{
		"high-early-new", // 高：截止最早，创建较新
		"high-early-old", // 高：截止相同，创建较旧
		"high-late",      // 高：截止较晚
		"high-nodue",     // 高：无截止日期，排在有日期的后面
		"medium-nodue",   // 中
		"none-open",      // 未设置
		"done-high",      // 已完成在最后
	}
	if got := idsOf(items); !slices.Equal(got, want) {
		t.Errorf("Sort 顺序 = %v，想要 %v", got, want)
	}
}

// TestSortStable 覆盖完全相同键值时的稳定性：保持原有顺序。
func TestSortStable(t *testing.T) {
	items := []Todo{
		{ID: "first", Priority: PriorityMedium, CreatedAt: moment(1)},
		{ID: "second", Priority: PriorityMedium, CreatedAt: moment(1)},
		{ID: "third", Priority: PriorityMedium, CreatedAt: moment(1)},
	}
	Sort(items)
	want := []string{"first", "second", "third"}
	if got := idsOf(items); !slices.Equal(got, want) {
		t.Errorf("Sort 稳定顺序 = %v，想要 %v", got, want)
	}
}

// TestDueSoon 覆盖待办提醒的筛选与排序：过期、今天、明天，档内按重要级与创建时间。
func TestDueSoon(t *testing.T) {
	items := []Todo{
		{ID: "overdue-newer", Priority: PriorityMedium, DueOn: "2026-12-09", CreatedAt: moment(20)},
		{ID: "overdue-older", Priority: PriorityHigh, DueOn: "2026-12-09", CreatedAt: moment(10)},
		{ID: "overdue-early", Priority: PriorityNone, DueOn: "2026-12-08", CreatedAt: moment(5)},
		{ID: "today-old", Priority: PriorityHigh, DueOn: testToday, CreatedAt: moment(3)},
		{ID: "today-new", Priority: PriorityHigh, DueOn: testToday, CreatedAt: moment(4)},
		{ID: "tomorrow", Priority: PriorityLow, DueOn: "2026-12-12", CreatedAt: moment(2)},
		{ID: "later", Priority: PriorityHigh, DueOn: "2026-12-13", CreatedAt: moment(1)},
		{ID: "done-overdue", Done: true, Priority: PriorityHigh, DueOn: "2026-12-10", CreatedAt: moment(1)},
		{ID: "no-due", Priority: PriorityHigh, CreatedAt: moment(1)},
	}
	before := idsOf(items)

	soon := DueSoon(items, testToday)
	want := []string{
		"overdue-early", // 过期最早
		"overdue-older", // 同一天过期，重要级高
		"overdue-newer", // 同一天过期，重要级中，创建较新
		"today-new",     // 今天到期，创建较新
		"today-old",     // 今天到期，创建较旧
		"tomorrow",      // 明天到期
	}
	if got := idsOf(soon); !slices.Equal(got, want) {
		t.Errorf("DueSoon 顺序 = %v，想要 %v", got, want)
	}
	if after := idsOf(items); !slices.Equal(before, after) {
		t.Errorf("DueSoon 不应修改原列表：%v 变成了 %v", before, after)
	}
}

// TestVisible 覆盖三种筛选条件与未知筛选值。
func TestVisible(t *testing.T) {
	items := []Todo{
		{ID: "open-high", Priority: PriorityHigh},
		{ID: "done-low", Done: true, Priority: PriorityLow},
		{ID: "open-none"},
	}
	cases := []struct {
		name   string
		filter Filter
		want   []string
	}{
		{"全部", FilterAll, []string{"open-high", "done-low", "open-none"}},
		{"进行中", FilterOpen, []string{"open-high", "open-none"}},
		{"已完成", FilterDone, []string{"done-low"}},
		{"未知筛选按全部处理", Filter(9), []string{"open-high", "done-low", "open-none"}},
	}
	for _, testCase := range cases {
		got := idsOf(Visible(items, testCase.filter))
		if !slices.Equal(got, testCase.want) {
			t.Errorf("%s：Visible = %v，想要 %v", testCase.name, got, testCase.want)
		}
	}
	if got := Visible([]Todo{}, FilterOpen); got == nil || len(got) != 0 {
		t.Errorf("空列表应返回非 nil 的空切片，得到 %#v", got)
	}
}

// TestProgressAndCountOpen 覆盖进度与未完成计数。
func TestProgressAndCountOpen(t *testing.T) {
	items := []Todo{
		{ID: "done", Done: true},
		{ID: "open-1"},
		{ID: "open-2"},
	}
	done, total := Progress(items)
	if done != 1 || total != 3 {
		t.Errorf("Progress = (%d, %d)，想要 (1, 3)", done, total)
	}
	if got := CountOpen(items); got != 2 {
		t.Errorf("CountOpen = %d，想要 2", got)
	}
	done, total = Progress(nil)
	if done != 0 || total != 0 {
		t.Errorf("空列表 Progress = (%d, %d)，想要 (0, 0)", done, total)
	}
	if got := CountOpen(nil); got != 0 {
		t.Errorf("空列表 CountOpen = %d，想要 0", got)
	}
}
