// Package main 是流记的入口：读版本号、开窗口、装配应用，最后等事件循环退出。
package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"runtime"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/shared/design"
	"flowlog-desktop/internal/workspace"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	// MyGo 内置控件（日历、日期框等）的中文文案。
	_ "github.com/egoist/mygo/locales/zh-Hans"
)

// configRaw 是仓库根目录的 mygo.json：从这里读版本号，避免版本号写两处。
//
//go:embed mygo.json
var configRaw []byte

// changelog 是仓库根目录的 CHANGELOG.md：设置页会展示当前版本的说明。
//
//go:embed CHANGELOG.md
var changelog string

// appConfig 是 mygo.json 里 main 需要的字段。
type appConfig struct {
	// Version 是当前版本号。
	Version string `json:"version"`
	// Name 是应用名。
	Name string `json:"name"`
}

// main 是程序入口：声明语言、打开数据库、开窗口，最后等事件循环退出。
func main() {
	config := appConfig{Name: "FlowLog"}
	if err := json.Unmarshal(configRaw, &config); err != nil {
		log.Fatalf("读取 mygo.json: %v", err)
	}

	// 语言与身份必须在创建窗口之前设置：标题、内置控件与路径都依赖它们。
	mygo.App.SetLanguages("zh-Hans", "en")
	if config.Name != "" {
		mygo.App.SetName(config.Name)
	}
	if config.Version != "" {
		mygo.App.SetVersion(config.Version)
	}

	// 单实例：已经有一个流记在运行时，把窗口叫到前面并退出这次启动，
	// 避免两个实例同时写同一个数据库。
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	var application *app.App

	mygo.App.OnSecondInstance(func(args []string, dir string) {
		if application == nil {
			return
		}
		if window := application.Window; window != nil {
			window.Show()
			window.Focus()
		}
	})
	mygo.App.WhenReady(func() {
		created, err := app.New(config.Version, changelog)
		if err != nil {
			log.Fatal(err)
		}
		application = created

		window := mygo.NewWindow(mygo.WindowOptions{
			Title:     "流记 · FlowLog",
			Width:     1280,
			Height:    840,
			MinWidth:  960,
			MinHeight: 620,
			// 记住窗口位置与大小
			StateKey: "main",
			// 自绘标题栏：去掉系统标题栏与按钮，由界面的标题栏补上
			TitleBarStyle:     mygo.TitleBarHidden,
			TitleBarHeight:    int(design.TitleBarHeight),
			HideWindowButtons: true,
			Content:           ui.View(func() { workspace.Root(created.Deps()) }),
		})
		created.SetWindow(window)
		created.Start()

		closeDefaultMenu()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if application != nil {
		application.Close()
	}
}

// closeDefaultMenu 去掉窗口内的菜单栏。
//
// 应用自己的动作都在界面里（标题栏与各页面），快捷键由 ui.Shortcut 处理，
// 所以 Windows / Linux 上不需要菜单。macOS 的系统菜单栏无法去掉，保留
// 「应用 / 编辑 / 窗口」三个标准菜单即可：输入框的复制粘贴、⌘Q 退出都靠它们。
func closeDefaultMenu() {
	if runtime.GOOS != "darwin" {
		mygo.App.SetMenu(nil)
		return
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleWindowMenu},
	}))
}
