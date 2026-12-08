package utils

import "flowlog-desktop/internal/shared/lang/locales"

// FormatMinutes 把分钟写成小时与分
//
// 例如  45 分钟 --> 1 小时 20 分
func FormatMinutes(m int) string {
	switch {
	case m <= 0:
		return ""
	case m < 60:
		return locales.TimeMinutes(m)
	case m%60 == 0:
		return locales.TimeHours(m / 60)
	default:
		return locales.TimeHoursMinutes(m/60, m%60)
	}
}
