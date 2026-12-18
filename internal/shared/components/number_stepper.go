package components

import (
	"math"
	"strconv"
	"strings"

	"flowlog-desktop/internal/shared/components/icon"
	"flowlog-desktop/internal/shared/design"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberStepper 是带减号/加号按钮的数字输入，行高与旁边的输入框一致。
//
// 参数 value 是绑定的数字信号；lo、hi 是允许范围；step 是每次增减的步长；
// label 是给读屏与自动化用的名称。
//
// MyGo 自带的 NumberInput 里两个步进按钮比输入框矮，和旁边控件对不齐；这里
// 用统一的 40 高输入框与 40 高的圆形按钮自己拼，保证高度一致。
func NumberStepper(value *ui.Signal[float64], lo, hi, step float64, label string) ui.Element {
	// 输入框显示文本与数字信号双向同步：输入合法数字时写回信号，信号变化时更新文本。
	text := ui.NewSignal(formatStepper(value.Peek()))
	ui.Watch(text.Get, func(raw string, _ string) {
		parsed, ok := parseStepper(raw)
		if !ok {
			return
		}
		clamped := clampStepper(parsed, lo, hi, step)
		if clamped != value.Peek() {
			value.Set(clamped)
		}
	})
	ui.Watch(value.Get, func(current float64, _ float64) {
		formatted := formatStepper(current)
		if text.Peek() != formatted {
			text.Set(formatted)
		}
	})

	stepBy := func(direction float64) {
		value.Set(clampStepper(value.Peek()+step*direction, lo, hi, step))
	}

	row := ui.Row().Style(s.Height(design.ControlHeight), s.Gap(6), s.Align(s.Center), s.NoShrink(true))
	row.Children(func() {
		input := ui.TextInput(text).Label(label)
		input.Style(
			s.Height(design.ControlHeight), s.Width(84), s.MinWidth(0),
		)
		stepButton("step-down", "Decrease", icon.Minus, func() bool { return value.Get() > lo },
			func() { stepBy(-1) })
		stepButton("step-up", "Increase", icon.Plus, func() bool { return value.Get() < hi },
			func() { stepBy(1) })
	})
	return row
}

// stepButton 是数字输入旁的一个圆形步进按钮。
//
// 参数 key 是稳定身份，label 是无障碍名称，svg 是图标，enabled 返回是否可用，
// onClick 是点击动作。
func stepButton(key any, label string, svg *ui.SVG, enabled func() bool, onClick func()) ui.Element {
	palette := design.PaletteOf()
	foreground := func() s.Color {
		if enabled() {
			return palette.OnSurfaceVariant
		}
		return palette.Outline
	}
	button := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(design.ControlHeight), s.Height(design.ControlHeight),
		s.Radius(design.ControlHeight/2),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(palette.OutlineVariant),
		s.TextColor(foreground),
		s.Hover(s.Background(palette.OnSurface.Alpha(0.06))),
		s.Pressed(s.Background(palette.OnSurface.Alpha(0.12))),
	)
	button.Children(func() {
		ui.Icon(svg).Style(
			s.Width(design.FontBody), s.Height(design.FontBody),
			s.TextColor(foreground),
		)
	})
	button.Disabled(func() bool { return !enabled() })
	return button.OnClick(onClick)
}

// formatStepper 把数字写成输入框里的文本：整数不带小数点，最多两位小数。
//
// 参数 value 是要显示的数字。
func formatStepper(value float64) string {
	if value == math.Trunc(value) {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', 2, 64)
}

// parseStepper 把输入框文本解析成数字。
//
// 参数 raw 是用户输入的文本；不是合法数字时返回 false。
func parseStepper(raw string) (float64, bool) {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, false
	}
	return parsed, true
}

// clampStepper 把数字收进范围并按步长对齐。
//
// 参数 value 是要收拢的数字，lo 与 hi 是范围，step 是步长（<=0 时不对齐）。
func clampStepper(value, lo, hi, step float64) float64 {
	value = math.Max(lo, math.Min(hi, value))
	if step > 0 {
		value = lo + math.Round((value-lo)/step)*step
	}
	return math.Max(lo, math.Min(hi, value))
}
