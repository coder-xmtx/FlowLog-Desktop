package components

import (
	"flowlog-desktop/resources"
	"sync"

	"github.com/egoist/mygo/ui"
)

// iconOnce 让应用图标只在第一次用到时解码一次
var iconOnce = sync.OnceValue(func() *ui.Bitmap {
	bmp, err := ui.DecodeBitmap(resources.Icon)
	if err != nil {
		return nil
	}
	return bmp
})

// Icon 返回应用图标的位图，失败时为 nil（界面会退回色块）
func AppIcon() *ui.Bitmap { return iconOnce() }
