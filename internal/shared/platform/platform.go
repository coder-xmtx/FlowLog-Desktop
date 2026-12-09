package platform

import (
	"flowlog-desktop/internal/shared/lang/locales"
	"runtime"
	"runtime/debug"
	"strings"
)

// CmdName 是平台上的快捷键修饰键写法，用于界面上的提示文字
var CmdName = func() string {
	if runtime.GOOS == "darwin" {
		return "⌘"
	}
	return "Ctrl"
}()

// MyGoVersion 从构建信息里读出实际链接进来的 MyGo 版本，不写死。
func MyGoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, dep := range info.Deps {
		if dep.Path == "github.com/egoist/mygo" {
			return dep.Version
		}
	}
	return ""
}

// MyGoVersionText 返回可展示的 MyGo 版本
func MyGoVersionText() string {
	if v := MyGoVersion(); v != "" && v != "(devel)" {
		return v
	}
	return locales.UpdateLocalBuild()
}

// GoVersion 返回编译这个程序用的 Go 版本。
func GoVersion() string {
	return strings.TrimPrefix(runtime.Version(), "go")
}

// PlatformName 返回当前平台的中文名
func PlatformName() string {
	switch runtime.GOOS {
	case "windows":
		return "Windows"
	case "darwin":
		return "macOS"
	case "linux":
		return "Linux"
	}
	return runtime.GOOS
}
