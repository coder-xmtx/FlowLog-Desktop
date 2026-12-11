// Package feedback 是全局的用户反馈中心：提示（Toast）与确认框。
//
// feature 的服务层（比如删除一条记录要弹确认、保存失败要提示）不直接画界面，
// 而是把请求交给这里；workspace 在外壳上渲染提示队列与确认框。这样每个
// feature 都不依赖外壳，也都能给用户一致的反馈。
package feedback

import (
	"github.com/egoist/mygo/ui"
)

// 提示的语气。
const (
	// ToneInfo 是普通提示。
	ToneInfo = "info"
	// ToneSuccess 是操作成功的提示。
	ToneSuccess = "success"
	// ToneError 是错误提示。
	ToneError = "error"
)

// Toast 是一条待展示的提示。
type Toast struct {
	// Title 是标题，同时用作去重标识。
	Title string
	// Description 是补充说明，可为空。
	Description string
	// Tone 是语气，取 ToneInfo / ToneSuccess / ToneError。
	Tone string
	// Action 是动作按钮的文字，为空表示没有按钮。
	Action string
	// OnAction 是动作按钮的点击回调，可为 nil。
	OnAction func()
}

// Request 是一次确认框请求。
type Request struct {
	// Title 是确认框标题。
	Title string
	// Message 是正文说明。
	Message string
	// ConfirmLabel 是确认按钮文字。
	ConfirmLabel string
	// CancelLabel 是取消按钮文字。
	CancelLabel string
	// Danger 为真时确认按钮用危险色（删除类操作）。
	Danger bool
	// OnConfirm 是确认后的回调，可为 nil。
	OnConfirm func()
	// OnCancel 是取消后的回调，可为 nil。
	OnCancel func()
}

// Center 是提示与确认框的中心。
//
// 它只保存状态、不画界面：workspace 监听 ToastSeq 取走提示队列，
// 监听 ConfirmOpen 展示确认框。所有方法都应在主线程（界面事件、
// Post 回来的后台任务）里调用。pending 只在主线程读写，用来判断
// 确认框是被按钮关闭的，还是被用户按 Esc / 点遮罩关掉的。
type Center struct {
	toasts      []Toast
	toastSeq    *ui.Signal[int]
	confirmOpen *ui.Signal[bool]
	request     *ui.Signal[Request]
	pending     bool
}

// New 创建反馈中心。
func New() *Center {
	return &Center{
		toastSeq:    ui.NewSignal(0),
		confirmOpen: ui.NewSignal(false),
		// Request 里带回调函数，不可比较，用 NewSignalFunc 并让每次写入都算变化。
		request: ui.NewSignalFunc(Request{}, nil),
	}
}

// Toast 排入一条普通提示。
//
// 参数 title 是标题，description 是补充说明（可为空）。
func (c *Center) Toast(title, description string) {
	c.push(Toast{Title: title, Description: description, Tone: ToneInfo})
}

// Success 排入一条成功提示。
//
// 参数含义同 Toast。
func (c *Center) Success(title, description string) {
	c.push(Toast{Title: title, Description: description, Tone: ToneSuccess})
}

// Error 排入一条错误提示。
//
// 参数含义同 Toast。
func (c *Center) Error(title, description string) {
	c.push(Toast{Title: title, Description: description, Tone: ToneError})
}

// Undo 排入一条带撤销按钮的提示。
//
// 参数 title 是标题，action 是按钮文字，undo 是点击按钮后的动作。
func (c *Center) Undo(title, action string, undo func()) {
	c.push(Toast{Title: title, Action: action, OnAction: undo, Tone: ToneInfo})
}

// push 把提示排进队列，并让界面的监听信号加一。
func (c *Center) push(toast Toast) {
	c.toasts = append(c.toasts, toast)
	c.toastSeq.Set(c.toastSeq.Peek() + 1)
}

// ToastSeq 是提示队列的版本号：界面在 Watch 里读它，数值变化就去 TakeToasts。
func (c *Center) ToastSeq() *ui.Signal[int] {
	return c.toastSeq
}

// TakeToasts 取走攒下的提示，交给界面展示。
func (c *Center) TakeToasts() []Toast {
	toasts := c.toasts
	c.toasts = nil
	return toasts
}

// Ask 打开一个确认框。
//
// 参数 request 描述标题、正文、按钮与回调；已有确认框未关闭时会被替换，
// 旧请求的 OnCancel 不会执行。
func (c *Center) Ask(request Request) {
	c.request.Set(request)
	c.pending = true
	c.confirmOpen.Set(true)
}

// ConfirmOpen 控制确认框显示，交给 ui.Dialog 绑定。
func (c *Center) ConfirmOpen() *ui.Signal[bool] {
	return c.confirmOpen
}

// Request 是当前确认框的内容；确认框打开时读取它。
func (c *Center) Request() *ui.Signal[Request] {
	return c.request
}

// ResolveConfirm 关闭确认框并执行对应的回调。
//
// 参数 confirmed 为 true 表示用户点了确认按钮，否则是取消。
func (c *Center) ResolveConfirm(confirmed bool) {
	if !c.pending {
		return
	}
	request := c.request.Peek()
	c.pending = false
	c.request.Set(Request{})
	c.confirmOpen.Set(false)
	if confirmed {
		if request.OnConfirm != nil {
			request.OnConfirm()
		}
		return
	}
	if request.OnCancel != nil {
		request.OnCancel()
	}
}

// CancelPending 处理“确认框被 Esc 或点遮罩关掉”的情况：执行 OnCancel。
//
// 外壳在 ConfirmOpen 由真变假时调用它；已经由 ResolveConfirm 关闭的请求
// 不会重复执行回调。
func (c *Center) CancelPending() {
	if !c.pending {
		return
	}
	request := c.request.Peek()
	c.pending = false
	c.request.Set(Request{})
	if request.OnCancel != nil {
		request.OnCancel()
	}
}
