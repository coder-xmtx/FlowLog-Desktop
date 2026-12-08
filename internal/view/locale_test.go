package view

import (
	"testing"

	"github.com/egoist/mygo/i18n"
)

// useLocale 把界面语言钉在 tag 上，测试结束时恢复成源语言。
//
// 应用的运行期用 mygo.App.SetLocale 换语言；它要主线程，跑在测试里等不到，
// 所以这里直接换掉 catalog 取语言的那一个函数（i18n.SetLocaleFunc）。
func useLocale(t *testing.T, tag string) {
	t.Helper()
	i18n.SetLocaleFunc(func() string { return tag })
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
}
