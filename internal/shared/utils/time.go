package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"flowlog-desktop/internal/shared/lang"
	"flowlog-desktop/internal/shared/lang/locales"
)

// ShortDateTimeLayout 是「1 月 2 日 15:04」的布局，英文为 "Jan 2 15:04"。
func ShortDateTimeLayout() string {
	if lang.IsEnglish() {
		return "Jan 2 15:04"
	}
	return "1 月 2 日 15:04"
}

// ShortDateLayout 是「1 月 2 日」的布局，英文为 "Jan 2"。
func ShortDateLayout() string {
	if lang.IsEnglish() {
		return "Jan 2"
	}
	return "1月2日"
}

// 日期与时间的显示：中文用「11 月 13 日」这种写法，英文用 "Nov 13"。

// enMonths 是英文月份缩写。
var enMonths = [...]string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

// enWeekdays 是英文星期的全称，按 time.Weekday 排列。
var enWeekdays = [...]string{
	"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
}

// DisplayDate 返回「11 月 13 日」，英文为 "Nov 13"。
func DisplayDate(s string) string {
	t := MustDate(s)
	if t.IsZero() {
		return s
	}
	if lang.IsEnglish() {
		return fmt.Sprintf("%s %d", enMonths[int(t.Month())-1], t.Day())
	}
	return fmt.Sprintf("%d 月 %d 日", int(t.Month()), t.Day())
}

// DisplayDateFull 返回「2026 年 11 月 13 日」，英文为 "Nov 13, 2026"。
func DisplayDateFull(s string) string {
	t := MustDate(s)
	if t.IsZero() {
		return s
	}
	if lang.IsEnglish() {
		return fmt.Sprintf("%s %d, %d", enMonths[int(t.Month())-1], t.Day(), t.Year())
	}
	return fmt.Sprintf("%d 年 %d 月 %d 日", t.Year(), int(t.Month()), t.Day())
}

// MonthTitle 返回月历的标题「2026 年 11 月」，英文为 "November 2026"。
func MonthTitle(year int, month time.Month) string {
	if lang.IsEnglish() {
		return enMonths[int(month)-1] + " " + fmt.Sprint(year)
	}
	return fmt.Sprintf("%d 年 %d 月", year, int(month))
}

// WeekdayHead 返回月历表头的星期缩写：「一」…「日」或 "Mo"…"Su"。
func WeekdayHead(t time.Time) string {
	if lang.IsEnglish() {
		return [...]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}[int(t.Weekday())]
	}
	return [...]string{"日", "一", "二", "三", "四", "五", "六"}[int(t.Weekday())]
}

// RelativeDay 返回「今天」「昨天」「前天」或空字符串。
func RelativeDay(s string) string {
	t, err := ParseDate(s)
	if err != nil {
		return ""
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	diff := int(today.Sub(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)).Hours() / 24)
	switch diff {
	case 0:
		return locales.DateToday()
	case 1:
		return locales.DateYesterday()
	case 2:
		return locales.DateDayBeforeYesterday()
	}
	return ""
}

// DayLabel 是月历里一天的读屏文字：「11 月 13 日」或 "Nov 13"。
func DayLabel(year int, month time.Month, day int) string {
	return DisplayDate(time.Date(year, month, day, 0, 0, 0, 0, time.Local).Format(DateLayout))
}

// DateLayout 是日期在主键、文件名与界面里的统一格式。
const DateLayout = "2006-01-02"

// ParseDate 解析 "2006-01-02" 形式的日期。
func ParseDate(s string) (time.Time, error) {
	return time.ParseInLocation(DateLayout, s, time.Local)
}

// MustDate 返回 s 对应的日期，解析失败时返回零值。
func MustDate(s string) time.Time {
	t, err := ParseDate(s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Today 返回今天的日期字符串。
func Today() string {
	return time.Now().Format(DateLayout)
}

// FormatClock 返回 "15:04" 形式的时刻；零值返回空字符串。
//
// 参数 t 是要格式化的时刻。
func FormatClock(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("15:04")
}

// DayAfter 返回 date 之后 n 天的日期字符串。
func DayAfter(date string, n int) string {
	t := MustDate(date)
	if t.IsZero() {
		return date
	}
	return t.AddDate(0, 0, n).Format(DateLayout)
}

// Weekday 返回「星期四」，英文为 "Thursday"。
func Weekday(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	if lang.IsEnglish() {
		return enWeekdays[int(t.Weekday())]
	}
	return [...]string{locales.WeekdaySun(), locales.WeekdayMon(), locales.WeekdayTue(), locales.WeekdayWed(), locales.WeekdayThu(), locales.WeekdayFri(), locales.WeekdaySat()}[int(t.Weekday())]
}

// WeekdayShort 返回「周四」，英文为 "Thu"。
func WeekdayShort(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	if lang.IsEnglish() {
		return [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}[int(t.Weekday())]
	}
	return "周" + []string{"日", "一", "二", "三", "四", "五", "六"}[int(t.Weekday())]
}

// DayNumber 返回日期是这一年的第几天。
func DayNumber(t time.Time) int { return t.YearDay() }

// NewID 返回 16 位十六进制随机 ID。
//
// 用随机数而不是自增：数据在设备之间复制、合并时不会冲突。
func NewID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("t%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
