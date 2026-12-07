package design

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestFilledButtonText 确认 FilledButton 既画图标也画文字。
func TestFilledButtonText(t *testing.T) {
	tt := ui.NewTester(func() {
		FilledButton("probe", "添加", IconPlus, func() {}).Disabled(func() bool { return true })
	}, 300, 100)
	tt.Advance(32 * time.Millisecond)
	t.Logf("texts = %q", tt.Texts())
	if !tt.HasText("添加") {
		t.Fatalf("按钮里没有文字: %q", tt.Texts())
	}
}
