package utils

import (
	"fmt"

	"flowlog-desktop/internal/shared/lang/locales"
)

// FormatSize 把字节数写成人类可读的大小，例如 "12.3 KB"。
//
// 参数 bytes 是字节数；负数按 0 处理。
func FormatSize(bytes int64) string {
	if bytes < 0 {
		bytes = 0
	}
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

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
