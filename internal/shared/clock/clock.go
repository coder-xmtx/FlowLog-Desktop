// Package clock 维护界面用的“今天”和“现在”两个信号，并在跨零点时更新它们。
//
// MyGo 1.0 的视图只运行一次，所以“今天”不能靠每帧读取系统时间来跟新：
// 它必须是一个信号，由后台循环在日期变化时写入。所有需要“今天”的功能
// （待办截止状态、学记的默认日期、概览统计）都从这里读，保证同一时刻
// 全应用看到的是同一天。
package clock

import (
	"time"

	"flowlog-desktop/internal/shared/utils"

	"github.com/egoist/mygo/ui"
)

// Clock 是应用的时钟状态。
type Clock struct {
	// Today 是今天的日期字符串，格式 2006-01-02。
	Today *ui.Signal[string]
	// Now 是当前时刻，每分钟更新一次；问候语与日期都跟着它。
	Now *ui.Signal[time.Time]
}

// New 创建时钟，初值是系统当前时间。
func New() *Clock {
	now := time.Now()
	return &Clock{
		Today: ui.NewSignal(now.Format(utils.DateLayout)),
		Now:   ui.NewSignal(now),
	}
}

// Start 启动每分钟一次的日期检查，跨零点时更新 Today。
//
// 参数 post 把回调送到界面主线程执行（通常是 app.Post）：信号只能在主线程写。
// 这个函数立即返回，循环在后台 goroutine 里跑，进程退出时随之结束。
func (c *Clock) Start(post func(func())) {
	go func() {
		for {
			time.Sleep(time.Minute)
			now := time.Now()
			post(func() { c.Now.Set(now) })
			if today := now.Format(utils.DateLayout); today != c.Today.Peek() {
				post(func() { c.Today.Set(today) })
			}
		}
	}()
}
