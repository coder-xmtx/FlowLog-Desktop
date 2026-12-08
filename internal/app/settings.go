package app

import (
	"strings"

	"flowlog-desktop/internal/features/settings"
	"flowlog-desktop/internal/shared/lang"
	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo"
)

// 设置相关的动作：称呼引导、外观切换、问候语。
//
// 具体怎么画在 internal/pages/settings.go 与 internal/view 的引导弹窗里。

// FinishOnboarding 保存称呼并结束引导。
func (a *App) FinishOnboarding() {
	name := strings.TrimSpace(a.Onboarding.Name.Peek())
	if name == "" {
		a.Onboarding.Err.Set(locales.HomeEnterNamePlaceholder())
		return
	}
	st := a.Settings.Peek()
	st.UserName = name
	st.Onboarded = true
	a.Settings.Set(st)
	a.SaveSettings()
	a.Onboarding.Open.Set(false)
	a.Toast(locales.HomeWelcome(), locales.GreetingWithName(name))
}

// SkipOnboarding 跳过引导：不写称呼，但记住已经问过了。
func (a *App) SkipOnboarding() {
	st := a.Settings.Peek()
	st.Onboarded = true
	a.Settings.Set(st)
	a.SaveSettings()
	a.Onboarding.Open.Set(false)
}

// GreetingName 返回可以用来问候的称呼，没设置时返回空字符串。
func (a *App) GreetingName() string {
	return strings.TrimSpace(a.Settings.Get().UserName)
}

// ToggleTheme 在浅色与深色之间切换，并写库。
//
// 「跟随系统」时按当前实际显示的那一套取反。
func (a *App) ToggleTheme() {
	if a.EffectiveDarkNow() {
		a.SetTheme(settings.ThemeLight)
		return
	}
	a.SetTheme(settings.ThemeDark)
}

// EffectiveDarkNow 是给没有 Context 的调用点用的近似值：
// 「跟随系统」时读上一帧实际用的深浅色（LastDark）。
func (a *App) EffectiveDarkNow() bool {
	switch a.Settings.Peek().Theme {
	case settings.ThemeLight:
		return false
	case settings.ThemeDark:
		return true
	}
	return a.LastDark.Peek()
}

// SetTheme 设置外观并落库（"dark" / "light" / "system"）。
func (a *App) SetTheme(theme string) {
	theme = settings.NormalizeTheme(theme)
	st := a.Settings.Peek()
	if theme == st.Theme {
		return
	}
	st.Theme = theme
	a.Settings.Set(st)
	a.SaveSettings()
}

// SetLanguage 切换界面语言：写进设置并立即换掉当前语言，
// 页面与 MyGo 的内置控件（日历、日期框等）都跟着换。
func (a *App) SetLanguage(tag string) {
	tag = lang.Normalize(tag)
	st := a.Settings.Peek()
	if tag == st.Language {
		return
	}
	st.Language = tag
	a.Settings.Set(st)
	a.SaveSettings()
	mygo.App.SetLocale(tag)
	a.Router.Replace(a.Router.Path())
}

// ApplyLanguage 在启动时应用保存的语言。
func (a *App) ApplyLanguage() {
	tag := lang.Normalize(a.Settings.Peek().Language)
	st := a.Settings.Peek()
	if st.Language != tag {
		st.Language = tag
		a.Settings.Set(st)
	}
	mygo.App.SetLocale(tag)
}
