// Package platform 封装应用与操作系统打交道的部分：数据目录、文件对话框、
// 在系统文件管理器中打开路径，以及运行环境信息。
//
// 界面代码不直接调用 mygo 的路径与对话框接口，统一走这里，方便测试时替换
// 根目录（FLOWLOG_DATA），也让各 feature 对“应用把东西存在哪里”有一致的认识。
package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"flowlog-desktop/internal/shared/lang/locales"

	"github.com/egoist/mygo"
)

// 目录布局（打包后的 Windows 示例，其他平台把 %AppData% 换成对应目录）：
//
//	%AppData%/FlowLog/            应用根目录
//	├── data/                     数据库与备份
//	│   ├── flowlog.db
//	│   └── backups/
//	├── document/                 文稿模式默认的 Markdown 仓库
//	└── cache/
//	    └── wallpaper/            每日一图缓存（最近 7 天）
//
// 开发构建（go run / go tool mygo dev）使用项目下的 ./data 作为根目录，
// 避免污染用户目录；设置 FLOWLOG_DATA 时以它为根目录，便于测试与同步盘。

// 应用根目录名，位于系统应用数据目录之下。
const appFolderName = "FlowLog"

// rootCached 缓存解析好的应用根目录，避免每帧读环境变量与系统路径。
var rootCached string

// Root 返回应用根目录的绝对路径。
//
// 优先级：环境变量 FLOWLOG_DATA（测试或放到同步盘）> 开发构建的 ./data >
// 系统应用数据目录下的 FlowLog。同一进程内只解析一次。
func Root() (string, error) {
	if rootCached != "" {
		return rootCached, nil
	}
	root, err := resolveRoot()
	if err != nil {
		return "", err
	}
	rootCached = root
	return root, nil
}

// resolveRoot 按优先级算出应用根目录。
func resolveRoot() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("FLOWLOG_DATA")); dir != "" {
		return absolute(dir)
	}
	if mygo.IsDev() {
		// 开发时以项目根目录为应用根目录：数据库在 ./data，文稿在 ./document，
		// 缓存在 ./cache，都在 .gitignore 里。
		return absolute(".")
	}
	base, err := mygo.App.Path(mygo.PathAppData)
	if err != nil {
		return "", fmt.Errorf("读取应用数据目录: %w", err)
	}
	return absolute(filepath.Join(base, appFolderName))
}

// absolute 把路径转成绝对路径，并去掉末尾的分隔符。
func absolute(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("解析路径 %s: %w", path, err)
	}
	return filepath.Clean(abs), nil
}

// DataDir 返回数据库所在的目录（根目录下的 data）。
func DataDir() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "data"), nil
}

// DocumentsDir 返回文稿模式默认仓库的目录（根目录下的 document）。
func DocumentsDir() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "document"), nil
}

// CacheDir 返回缓存目录（根目录下的 cache）。
func CacheDir() (string, error) {
	root, err := Root()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "cache"), nil
}

// BackupsDir 返回自动备份目录（数据目录下的 backups）。
func BackupsDir() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "backups"), nil
}

// EnsureDir 创建目录（含父目录），返回创建后的路径。
//
// 参数 dir 是要保证存在的目录；失败时返回带路径的错误，便于界面提示。
func EnsureDir(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建目录 %s: %w", dir, err)
	}
	return dir, nil
}

// OpenPath 用系统默认方式打开文件或文件夹（文件夹会在文件管理器中打开）。
func OpenPath(path string) error {
	if err := mygo.Shell.OpenPath(path); err != nil {
		return fmt.Errorf("打开 %s: %w", path, err)
	}
	return nil
}

// ShowInFolder 在系统文件管理器中选中并显示某个文件。
func ShowInFolder(path string) {
	mygo.Shell.ShowItemInFolder(path)
}

// OpenURL 用系统默认浏览器打开链接。
func OpenURL(url string) error {
	return mygo.Shell.OpenExternal(url)
}

// dialogParent 是文件对话框的父窗口：让对话框以窗口为父窗口（macOS 上是表单）。
// 由 app 在窗口创建后设置；没有窗口时对话框仍然可用，只是不依附于窗口。
var dialogParent *mygo.Window

// SetDialogParent 记住主窗口，供后续文件对话框使用。
//
// 参数 window 是主窗口；传 nil 表示解除。
func SetDialogParent(window *mygo.Window) {
	dialogParent = window
}

// markdownFilter 是 Markdown 文件的对话框过滤条件。
func markdownFilter() []mygo.FileFilter {
	return []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md", "markdown"}}}
}

// PickOpenMarkdown 让用户选择一个 Markdown 文件。
//
// 返回值是绝对路径；用户取消时返回空字符串与 nil。
// 这个函数会阻塞到对话框关闭，界面代码应在 goroutine 里调用它，再把结果 Post 回主线程。
func PickOpenMarkdown(title string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  dialogParent,
		Title:   title,
		Filters: markdownFilter(),
	})
	if err != nil {
		return "", fmt.Errorf("打开文件对话框: %w", err)
	}
	if len(paths) == 0 {
		return "", nil
	}
	return paths[0], nil
}

// PickOpenFile 让用户选择一个文件，并返回它的绝对路径。
//
// 参数 title 是对话框标题，filters 是文件类型过滤（可为空表示全部文件）。
// 用户取消时返回空字符串与 nil。
func PickOpenFile(title string, filters []mygo.FileFilter) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  dialogParent,
		Title:   title,
		Filters: filters,
	})
	if err != nil {
		return "", fmt.Errorf("打开文件对话框: %w", err)
	}
	if len(paths) == 0 {
		return "", nil
	}
	return paths[0], nil
}

// PickSaveMarkdown 让用户选择保存 Markdown 文件的位置。
//
// 参数 defaultName 是建议的文件名。返回值是绝对路径；用户取消时返回空字符串与 nil。
func PickSaveMarkdown(title, defaultName string) (string, error) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      dialogParent,
		Title:       title,
		DefaultPath: defaultName,
		Filters:     markdownFilter(),
	})
	if err != nil {
		return "", fmt.Errorf("保存文件对话框: %w", err)
	}
	return path, nil
}

// PickFolder 让用户选择一个文件夹（用于打开或新建文稿仓库）。
//
// 返回值是绝对路径；用户取消时返回空字符串与 nil。
func PickFolder(title string) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    dialogParent,
		Title:     title,
		Directory: true,
	})
	if err != nil {
		return "", fmt.Errorf("打开文件夹对话框: %w", err)
	}
	if len(paths) == 0 {
		return "", nil
	}
	return paths[0], nil
}

// PickSaveAnyFile 让用户选择任意文件保存位置（用于把每日一图保存到本地）。
//
// 参数 title 是对话框标题，defaultName 是建议文件名，filters 是文件类型过滤。
func PickSaveAnyFile(title, defaultName string, filters []mygo.FileFilter) (string, error) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      dialogParent,
		Title:       title,
		DefaultPath: defaultName,
		Filters:     filters,
	})
	if err != nil {
		return "", fmt.Errorf("保存文件对话框: %w", err)
	}
	return path, nil
}

// CmdName 返回界面提示里修饰键的写法：macOS 是 ⌘，其他平台是 Ctrl。
func CmdName() string {
	if runtime.GOOS == "darwin" {
		return "⌘"
	}
	return "Ctrl"
}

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

// MyGoVersionText 返回可展示的 MyGo 版本，开发构建时返回本机构建。
func MyGoVersionText() string {
	if v := MyGoVersion(); v != "" && v != "(devel)" {
		return v
	}
	return locales.UpdateLocalBuild()
}

// GoVersion 返回编译这个程序用的 Go 版本（去掉 go 前缀）。
func GoVersion() string {
	return strings.TrimPrefix(runtime.Version(), "go")
}

// PlatformName 返回当前平台的名字。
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
