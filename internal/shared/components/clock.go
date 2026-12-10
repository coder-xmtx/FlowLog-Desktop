package components

import (
	"flowlog-desktop/internal/shared/design"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// clock 在标题栏左侧显示当前时间（24 小时制），每分钟走一格
func Clock() {
	c := ui.Current()
	now := ui.NewSignal(c.Now())

	var tick func()
	tick = func() {
		// 用窗口自己的时钟算间隔
		at := now.Peek()
		next := at.Truncate(time.Minute).Add(time.Minute)
		c.After(next.Sub(at), func() {
			now.Set(c.Now())
			tick()
		})
	}
	tick()

	p := design.PaletteOf()
	ui.Text(func() string {
		return now.Get().Format("15:04")
	}).Style(
		s.FontSize(design.FontSmall),
		s.TextColor(p.OnSurfaceVariant),
		s.SingleLine(true),
		s.Padding(0, 10, 0),
	)
}
