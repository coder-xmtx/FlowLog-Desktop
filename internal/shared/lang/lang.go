// Package lang 是界面语言本身的辅助：文案在 locales 里，由 mygo 从
// catalog 生成，这里只放生成代码覆盖不到的那几件事——语言值的收敛、
// 当前是不是英文，以及少数需要在调用处拼接的分隔符。
//
// 语言由 mygo.App.SetLocale 决定（internal/app 的设置页调用它），
// 界面上的每一条文案都从 locales 取，不再经过运行时的查表。
package lang

import (
	"strings"

	"github.com/egoist/mygo/i18n"
)

// 支持的语言：中文是源语言，英文是译文。
const (
	// Chinese 是简体中文。
	Chinese = "zh-Hans"
	// English 是英文。
	English = "en"
)

// Normalize 把语言值收敛成 Chinese 或 English。
func Normalize(tag string) string {
	switch {
	case tag == English, strings.HasPrefix(tag, "en-"), strings.HasPrefix(tag, "en_"):
		return English
	default:
		return Chinese
	}
}

// IsEnglish 报告界面当前显示的是不是英文。
//
// 语言由 mygo 的 i18n 包统一决定，这里问的是同一个来源，所以日期、
// 星期这些手写的本地化与 catalog 里的译文不会各说各话。
func IsEnglish() bool {
	return strings.HasPrefix(i18n.Locale(), "en")
}

// Separator 是问候语与称呼之间的分隔：中文用全角逗号，英文用逗号加空格。
func Separator() string {
	if IsEnglish() {
		return ", "
	}
	return "，"
}
