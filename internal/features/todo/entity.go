package todo

import (
	"flowlog-desktop/internal/shared/lang/locales"
	"flowlog-desktop/internal/shared/utils"
	"strings"
)

// Todo 是一条待办，独立于学记。
type Todo struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
	// Created 是创建日期 "2026-11-14"。
	Created string `json:"created,omitempty"`
	// Due 是截止日期；空字符串表示没有截止日期。
	Due string `json:"due,omitempty"`
	// At 是创建时刻 "09:10"。
	At string `json:"at,omitempty"`
}

// DueState 描述一条待办相对今天的截止状态。
type DueState int

// 待办的截止状态，按紧急程度从高到低。
const (
	DueNone DueState = iota
	DueOverdue
	DueToday
	DueTomorrow
	DueLater
)

// DueStateOf 返回待办相对 today（"2006-01-02"）的截止状态。
func (t Todo) DueStateOf(today string) DueState {
	if strings.TrimSpace(t.Due) == "" {
		return DueNone
	}
	todayDate, err := utils.ParseDate(today)
	if err != nil {
		return DueNone
	}
	due, err := utils.ParseDate(t.Due)
	if err != nil {
		return DueNone
	}
	days := int(due.Sub(todayDate).Hours() / 24)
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

// DueLabel 返回给人看的截止文案。
func (t Todo) DueLabel(today string) string {
	switch t.DueStateOf(today) {
	case DueOverdue:
		return locales.TodoOverdueWith(utils.DisplayDate(t.Due))
	case DueToday:
		return locales.TodoDueToday()
	case DueTomorrow:
		return locales.TodoDueTomorrow()
	case DueLater:
		return utils.DisplayDate(t.Due)
	}
	return ""
}

// TodoProgress 返回一组待办的已完成数与总数。
func TodoProgress(todos []Todo) (done, total int) {
	for _, t := range todos {
		if t.Done {
			done++
		}
	}
	return done, len(todos)
}

// OpenTodos 返回还没完成的待办。
func OpenTodos(todos []Todo) []Todo {
	out := make([]Todo, 0, len(todos))
	for _, t := range todos {
		if !t.Done {
			out = append(out, t)
		}
	}
	return out
}

// DueSoon 返回需要今天关注的待办：已过期、今天到期、明天到期，只看未完成的。
//
// 顺序：过期的最先（越早越前），然后今天、明天；同一档按创建时间倒序。
func DueSoon(todos []Todo, today string) []Todo {
	out := make([]Todo, 0, 4)
	for _, t := range todos {
		switch t.DueStateOf(today) {
		case DueOverdue, DueToday, DueTomorrow:
			if !t.Done {
				out = append(out, t)
			}
		}
	}
	rank := func(t Todo) int {
		switch t.DueStateOf(today) {
		case DueOverdue:
			return 0
		case DueToday:
			return 1
		default:
			return 2
		}
	}
	// 稳定排序：同一档按 due 升序，再按创建时间倒序。
	for i := 1; i < len(out); i++ {
		for j := i; j > 0; j-- {
			a, b := out[j-1], out[j]
			ra, rb := rank(a), rank(b)
			swap := false
			switch {
			case ra != rb:
				swap = ra > rb
			case a.Due != b.Due:
				swap = a.Due > b.Due
			default:
				swap = a.Created < b.Created
			}
			if !swap {
				break
			}
			out[j-1], out[j] = b, a
		}
	}
	return out
}
