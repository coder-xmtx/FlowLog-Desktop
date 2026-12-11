// Package todo 实现待办功能：数据模型、SQLite 仓库与服务层。
//
// 本文件只有纯数据与逻辑：不访问数据库、不画界面、不产出本地化文案。
// 日期字段（DueOn 与 DueStateOf 的参照日期）统一使用 "2006-01-02" 文本格式；
// 时间字段（CreatedAt、DoneAt）是 time.Time，写库时换算成 unix 秒。
package todo

import (
	"sort"
	"strings"
	"time"

	"flowlog-desktop/internal/shared/utils"
)

// Priority 是待办的重要级。
//
// 数值越大越重要，这样按 priority DESC 排序就是「高 → 中 → 低 → 未设置」。
type Priority int

// 待办的重要级取值。
const (
	// PriorityNone 是默认值，表示没有设置重要级。
	PriorityNone Priority = iota
	// PriorityLow 是低重要级。
	PriorityLow
	// PriorityMedium 是中重要级。
	PriorityMedium
	// PriorityHigh 是高重要级。
	PriorityHigh
)

// Valid 报告 p 是不是已定义的重要级。
func (p Priority) Valid() bool {
	return p >= PriorityNone && p <= PriorityHigh
}

// ParsePriority 把文本解析成重要级。
//
// 参数 text 接受 "none"、"low"、"medium"、"high"（大小写与首尾空白不敏感），
// 空字符串也解析为 PriorityNone；无法识别时返回 PriorityNone。
func ParsePriority(text string) Priority {
	switch strings.ToLower(strings.TrimSpace(text)) {
	case "low":
		return PriorityLow
	case "medium":
		return PriorityMedium
	case "high":
		return PriorityHigh
	default:
		return PriorityNone
	}
}

// String 返回重要级的小写规范名："none"、"low"、"medium"、"high"。
//
// 未定义的重要级按 "none" 处理，保证文本表示总是可读。
func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "low"
	case PriorityMedium:
		return "medium"
	case PriorityHigh:
		return "high"
	default:
		return "none"
	}
}

// Todo 是一条待办，独立于学记。
type Todo struct {
	// ID 是随机十六进制主键。
	ID string `json:"id"`
	// Title 是待办标题，非空。
	Title string `json:"title"`
	// Done 表示是否已完成。
	Done bool `json:"done"`
	// Priority 是重要级，零值是 PriorityNone。
	Priority Priority `json:"priority"`
	// DueOn 是截止日期，格式 "2006-01-02"；空字符串表示没有截止日期。
	DueOn string `json:"dueOn,omitempty"`
	// CreatedAt 是创建时刻；零值表示未知（读旧数据时可能出现）。
	CreatedAt time.Time `json:"createdAt"`
	// DoneAt 是完成时刻；未完成时是零值。
	DoneAt time.Time `json:"doneAt,omitzero"`
}

// DueState 描述一条待办相对某一天的截止状态。
type DueState int

// 待办的截止状态，按紧急程度从高到低。
const (
	// DueNone 表示没有截止日期，或日期无法解析。
	DueNone DueState = iota
	// DueOverdue 表示截止日期已经过去。
	DueOverdue
	// DueToday 表示今天到期。
	DueToday
	// DueTomorrow 表示明天到期。
	DueTomorrow
	// DueLater 表示后天或更晚到期。
	DueLater
)

// DueStateOf 返回这条待办相对 today 的截止状态。
//
// 参数 today 是参照日期，格式 "2006-01-02"。DueOn 为空、或 today / DueOn
// 不合法时返回 DueNone；两者都按自然日比较，不受时区偏移影响。
func (t Todo) DueStateOf(today string) DueState {
	dueOn := strings.TrimSpace(t.DueOn)
	if dueOn == "" {
		return DueNone
	}
	todayDate, err := utils.ParseDate(strings.TrimSpace(today))
	if err != nil {
		return DueNone
	}
	dueDate, err := utils.ParseDate(dueOn)
	if err != nil {
		return DueNone
	}
	days := daysBetween(todayDate, dueDate)
	switch {
	case days < 0:
		return DueOverdue
	case days == 0:
		return DueToday
	case days == 1:
		return DueTomorrow
	}
	return DueLater
}

// daysBetween 返回从 from 到 to 相差的自然日数，to 晚于 from 时为正。
//
// 把日期换算成 UTC 零点再相减，避免夏令时造成 23/25 小时的一天。
func daysBetween(from, to time.Time) int {
	fromDay := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	toDay := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	return int(toDay.Sub(fromDay) / (24 * time.Hour))
}

// Sort 按界面顺序原地排列待办。
//
// 规则：未完成在前；同组按重要级从高到低；再按截止日期从早到晚，没有截止
// 日期的排在最后；最后按创建时间从新到旧。
func Sort(items []Todo) {
	sort.SliceStable(items, func(left, right int) bool {
		return todoLess(items[left], items[right])
	})
}

// todoLess 报告 a 是否应排在 b 之前，即 Sort 的比较规则。
func todoLess(a, b Todo) bool {
	if a.Done != b.Done {
		return !a.Done
	}
	priorityA, priorityB := normalizedPriority(a.Priority), normalizedPriority(b.Priority)
	if priorityA != priorityB {
		return priorityA > priorityB
	}
	dueA, dueB := strings.TrimSpace(a.DueOn), strings.TrimSpace(b.DueOn)
	if dueA != dueB {
		if dueA == "" {
			return false
		}
		if dueB == "" {
			return true
		}
		return dueA < dueB
	}
	return a.CreatedAt.After(b.CreatedAt)
}

// normalizedPriority 把未定义的重要级收敛成 PriorityNone。
func normalizedPriority(priority Priority) Priority {
	if !priority.Valid() {
		return PriorityNone
	}
	return priority
}

// Filter 是待办列表的筛选条件。
type Filter int

// 待办列表的筛选取值。
const (
	// FilterAll 显示全部待办。
	FilterAll Filter = iota
	// FilterOpen 只显示未完成的待办。
	FilterOpen
	// FilterDone 只显示已完成的待办。
	FilterDone
)

// Visible 按 filter 从 items 里挑出要显示的待办，保持原有顺序。
//
// 参数 items 是待办列表，不会被修改；参数 filter 是筛选条件，未定义的取值
// 按 FilterAll 处理。返回值总是新切片，空结果也不是 nil。
func Visible(items []Todo, filter Filter) []Todo {
	visible := make([]Todo, 0, len(items))
	for _, item := range items {
		switch filter {
		case FilterOpen:
			if item.Done {
				continue
			}
		case FilterDone:
			if !item.Done {
				continue
			}
		}
		visible = append(visible, item)
	}
	return visible
}

// Progress 返回 items 里已完成的条数与总条数。
//
// 参数 items 是待办列表；返回值 done 是已完成数，total 是总数。
func Progress(items []Todo) (done, total int) {
	for _, item := range items {
		if item.Done {
			done++
		}
	}
	return done, len(items)
}

// DueSoon 返回需要尽快关注的待办：未完成，且已过期、今天到期或明天到期。
//
// 参数 items 是待办列表，不会被修改；参数 today 是今天的日期 "2006-01-02"。
// 顺序：已过期的最前（截止日期越早越前），然后是今天到期、明天到期；同一档
// 先按重要级从高到低，再按创建时间从新到旧。返回值是新切片。
func DueSoon(items []Todo, today string) []Todo {
	soon := make([]Todo, 0, len(items))
	for _, item := range items {
		if item.Done {
			continue
		}
		switch item.DueStateOf(today) {
		case DueOverdue, DueToday, DueTomorrow:
			soon = append(soon, item)
		}
	}
	sort.SliceStable(soon, func(left, right int) bool {
		a, b := soon[left], soon[right]
		rankA, rankB := dueSoonRank(a, today), dueSoonRank(b, today)
		if rankA != rankB {
			return rankA < rankB
		}
		dueA, dueB := strings.TrimSpace(a.DueOn), strings.TrimSpace(b.DueOn)
		if dueA != dueB {
			return dueA < dueB
		}
		priorityA, priorityB := normalizedPriority(a.Priority), normalizedPriority(b.Priority)
		if priorityA != priorityB {
			return priorityA > priorityB
		}
		return a.CreatedAt.After(b.CreatedAt)
	})
	return soon
}

// dueSoonRank 返回一条待办在 DueSoon 结果里的档位：0 已过期、1 今天、2 明天。
func dueSoonRank(item Todo, today string) int {
	switch item.DueStateOf(today) {
	case DueOverdue:
		return 0
	case DueToday:
		return 1
	default:
		return 2
	}
}

// CountOpen 返回 items 里未完成的条数。
//
// 参数 items 是待办列表。
func CountOpen(items []Todo) int {
	count := 0
	for _, item := range items {
		if !item.Done {
			count++
		}
	}
	return count
}
