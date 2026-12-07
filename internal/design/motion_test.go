package design

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestHoverLayer 确认悬停时 state layer 真的出现：指针移进去以后，
// 透明底的那一层应该叠上 8% 的强调色。
func TestHoverLayer(t *testing.T) {
	base := s.RGBA(20, 20, 20, 1)
	tint := s.RGBA(255, 255, 255, 1)

	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(200), s.Height(80), s.Background(base)).Children(func() {
			ui.Box().Key("probe").Style(s.Width(200), s.Height(80), HoverLayer(tint))
		})
	}, 260, 140)
	tt.Advance(16 * time.Millisecond)

	start := sample(tt, 100, 60)
	tt.MoveTo(ui.Point{X: 100, Y: 60})
	tt.Advance(16 * time.Millisecond)
	end := sample(tt, 100, 60)

	if start == end {
		t.Fatalf("悬停前后颜色一样: %v", start)
	}
	// 白色 8% 叠在 20 上：每个通道约 20 + 0.08*(255-20) ≈ 39。
	want := color.RGBA{R: 39, G: 39, B: 39, A: 255}
	if !nearColor(end, want, 8) {
		t.Errorf("悬停色 = %v, 期望接近 %v", end, want)
	}
}

// sample 取测试器画面上的一个像素。
func sample(tt *ui.Tester, x, y int) color.RGBA {
	return tt.Image().RGBAAt(x, y)
}

// nearColor 判断两个颜色每个通道是否接近。
func nearColor(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
}
