package view

import (
	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/shared/components"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/shared/lang/locales"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmDialog 是全局的确认框：删除记录、恢复备份都用它。
func ConfirmDialog(a *app.App) {
	p := design.PaletteOf()
	components.Dialog(a.Confirm.Open, func() {
		ui.Text(a.Confirm.Title).Style(
			s.FontSize(design.FontHeading), s.FontWeight(600), s.TextColor(p.OnSurface))
		ui.Text(a.Confirm.Message).Style(
			s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.55))
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(4, 0, 0)).Children(func() {
			ui.Spacer()
			components.TextButton("confirm-cancel", locales.CommonCancel(), func() {
				a.Confirm.Open.Set(false)
			})
			components.FilledButton("confirm-yes", a.Confirm.Yes, nil, func() {
				a.Confirm.Open.Set(false)
				if f := a.Confirm.YesFunc; f != nil {
					f()
				}
			})
		})
	})
}

// OnboardingDialog 是首次启动时询问称呼的弹窗。
//
// 用户关掉它（Esc / 点外面）也算完成引导：设置里随时能改。
func OnboardingDialog(a *app.App) {
	ui.Watch(func() bool { return a.Onboarding.Open.Get() }, func(open bool, _ bool) {
		if open {
			return
		}
		st := a.Settings.Peek()
		if !st.Onboarded {
			st.Onboarded = true
			a.Settings.Set(st)
			a.SaveSettings()
		}
	})

	ui.Show(func() bool { return a.Onboarding.Open.Get() }, func() {
		onboardingDialog(a)
	})
}

// onboardingDialog 是引导弹窗本身。
func onboardingDialog(a *app.App) {
	p := design.PaletteOf()
	ob := &a.Onboarding

	components.Dialog(ob.Open, func() {
		ui.Column().Style(s.Width(420), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Text(locales.HomeLetGetAcquainted()).Style(
					s.FontSize(design.FontHero), s.FontWeight(600), s.TextColor(p.OnSurface))
				ui.Text(locales.HomeDisplayNameHint()).Style(
					s.FontSize(design.FontBody), s.TextColor(p.OnSurfaceVariant), s.LineHeight(1.6))
			})

			ui.Field(locales.FieldDisplayName(), func() {
				in := ui.TextInput(ob.Name).
					MaxLength(24).
					Placeholder(locales.HomeNameExample())
				in.OnSubmit(func() { a.FinishOnboarding() })
				el := in.Label(locales.FieldDisplayName()).Key("onboarding-name").AutoFocus()
				// 校验失败后把焦点送回输入框，用户可以直接接着打字。
				ui.Watch(func() string { return ob.Err.Get() }, func(v, _ string) {
					if v != "" && el.Valid() {
						el.Focus()
					}
				})
			})

			ui.Show(func() bool { return ob.Err.Get() != "" }, func() {
				ui.Text(func() string { return ob.Err.Get() }).Style(
					s.FontSize(design.FontSmall), s.TextColor(p.Error))
			})

			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				components.TextButton("onboarding-skip", locales.CommonSkip(), a.SkipOnboarding)
				ui.Spacer()
				components.FilledButton("onboarding-start", locales.HomeGetStarted(), nil, a.FinishOnboarding)
			})
		})
	})
}
