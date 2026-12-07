package view

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"flowlog-desktop/internal/app"
	"flowlog-desktop/internal/model"
	"flowlog-desktop/internal/store"

	"github.com/egoist/mygo/ui"
)

// sampleApp 造一个带几天样本数据的 App，测试与预览共用。
//
// 用 t.TempDir() 做数据目录：测试之间互不影响，也绝不碰用户真正的 data/。
func sampleApp(t *testing.T) *app.App {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), store.FileName))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	for _, d := range sampleDays() {
		if err := s.SaveDay(d); err != nil {
			t.Fatalf("SaveDay(%s): %v", d.Date, err)
		}
	}
	for _, note := range sampleNotes() {
		if err := s.SaveNote(note); err != nil {
			t.Fatalf("SaveNote(%s): %v", note.ID, err)
		}
	}
	for _, todo := range sampleTodos() {
		if err := s.SaveTodo(todo); err != nil {
			t.Fatalf("SaveTodo(%s): %v", todo.ID, err)
		}
	}
	st := model.DefaultSettings()
	st.UserName, st.Onboarded = "小明", true
	if err := s.SaveSettings(st); err != nil {
		t.Fatal(err)
	}

	a, err := app.New(s)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	// 预览不联网：背景图留空，走品牌渐变兜底。
	a.BG.Set(nil)
	// 设置页会展示当前版本的更新说明。
	a.SetReleaseNotes("# 更新日志\n\n## " + app.Version + "\n\n" +
		"- 全新 Material Design 3 界面\n" +
		"- 学记支持科目筛选与搜索高亮\n" +
		"- 自动备份\n")
	return a
}

// sampleDays 是几天的示例记录。
func sampleDays() []model.Day {
	today := model.MustDate(model.Today())
	return []model.Day{
		{
			Date: model.Today(),
			Entries: []model.Entry{
				{
					ID: "e-today-1", Subject: "计算机组成原理",
					Chapter: "第 4 章 存储系统", Section: "第 8 节 虚拟存储器",
					Points: []model.Point{
						{ID: "p1", Text: "页式虚拟存储器的地址映射和页表"},
						{ID: "p2", Text: "缺页中断的处理流程", Done: true},
					},
					Minutes: 45, At: "14:20",
				},
				{
					ID: "e-today-2", Subject: "数据结构",
					Chapter: "第 6 章 图", Section: "第 1 节 图的基本概念",
					Points: []model.Point{{ID: "p3", Text: "图的基本概念"}, {ID: "p4", Text: "邻接矩阵与邻接表"}},
					Note:   "先把邻接表的遍历写顺。", At: "21:05",
				},
			},
		},
		{
			Date: today.AddDate(0, 0, -1).Format(model.DateLayout),
			Entries: []model.Entry{{
				ID: "e-y1", Subject: "计算机组成原理",
				Chapter: "第 4 章 存储系统", Section: "第 8 节 虚拟存储器",
				Points: []model.Point{{ID: "p5", Text: "虚拟存储器的基本概念"}},
			}},
		},
		{
			Date: today.AddDate(0, 0, -3).Format(model.DateLayout),
			Entries: []model.Entry{
				{
					ID: "e-d3", Subject: "数据结构", Chapter: "第 6 章 树", Section: "第 3 节 二叉树的遍历",
					Points:  []model.Point{{ID: "p6", Text: "先序 / 中序 / 后序的非递归写法", Done: true}},
					Minutes: 60, At: "20:00",
				},
				{
					ID: "e-d3-2", Subject: "线性代数", Chapter: "第 5 章 特征值", Section: "第 2 节 相似对角化",
					Points: []model.Point{{ID: "p7", Text: "相似对角化的条件"}},
					Note:   "这块还不熟，下周再过一遍。", At: "22:10",
				},
			},
		},
		{
			Date: today.AddDate(0, 0, -6).Format(model.DateLayout),
			Entries: []model.Entry{{
				ID: "e-d6", Subject: "操作系统", Chapter: "第 2 章 进程", Section: "第 1 节 进程与线程",
				Points: []model.Point{{ID: "p8", Text: "进程状态转换"}, {ID: "p9", Text: "上下文切换的开销", Done: true}},
			}},
		},
	}
}

// sampleNotes 是两条随笔。
func sampleNotes() []model.Note {
	today := model.MustDate(model.Today())
	return []model.Note{
		{ID: "n1", Date: model.Today(), At: "22:10",
			Text: "今天把状态机那章看完了，比想象中顺。晚上去操场走了两圈，风很大。"},
		{ID: "n2", Date: today.AddDate(0, 0, -2).Format(model.DateLayout), At: "20:05",
			Text: "第一次用流记写随笔，先随手记一句。"},
	}
}

// sampleTodos 是几条待办，覆盖过期、今天到期、明天到期与无截止日期。
func sampleTodos() []model.Todo {
	today := model.Today()
	return []model.Todo{
		{ID: "t1", Text: "复习 B 树的分裂与合并", Created: today, At: "09:10",
			Due: model.DayAfter(today, 1)},
		{ID: "t2", Text: "做一章 408 真题", Created: today, Done: true, At: "09:12",
			Due: model.DayAfter(today, 2)},
		{ID: "t3", Text: "整理虚拟存储器的笔记", Created: today, At: "14:30"},
		{ID: "t4", Text: "交操作系统作业", Created: model.DayAfter(today, -3), At: "08:00",
			Due: model.DayAfter(today, -1)},
	}
}

// TestPreview 渲染各个页面，把 PNG 写到 FLOWLOG_PREVIEW 指定的目录。
//
//	go test ./internal/view -run TestPreview -v
func TestPreview(t *testing.T) {
	dir := os.Getenv("FLOWLOG_PREVIEW")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "flowlog-preview")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("建目录: %v", err)
	}

	a := sampleApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1200, 820)
	tt.Advance(300 * time.Millisecond)

	// 默认深色
	for _, p := range []struct{ path, name string }{
		{"/", "home"},
		{"/study", "study"},
		{"/notes", "notes"},
		{"/todo", "todo"},
		{"/settings", "settings"},
	} {
		gotoPage(tt, a, p.path)
		snap(t, dir, p.name, tt)
	}

	// 浅色
	a.SetTheme(model.ThemeLight)
	gotoPage(tt, a, "/")
	snap(t, dir, "home-light", tt)
	gotoPage(tt, a, "/study")
	snap(t, dir, "study-light", tt)
	a.SetTheme(model.ThemeDark)
	tt.Advance(300 * time.Millisecond)

	// 搜索命中高亮
	gotoPage(tt, a, "/study")
	a.Query.Set("虚拟存储器")
	tt.Advance(100 * time.Millisecond)
	snap(t, dir, "study-search", tt)
	a.Query.Set("")

	// 按科目筛选
	a.SubjectFilter.Set("数据结构")
	tt.Advance(100 * time.Millisecond)
	snap(t, dir, "study-filter", tt)
	a.SubjectFilter.Set("")

	// 写学记弹窗
	a.OpenEditor(model.Today(), "e-today-1")
	tt.Advance(100 * time.Millisecond)
	snap(t, dir, "editor", tt)
	a.Editor.Open.Set(false)
	tt.Advance(100 * time.Millisecond)

	// 写随笔弹窗（带内容）
	a.OpenNoteEditor(model.Today(), "n1")
	tt.Advance(100 * time.Millisecond)
	snap(t, dir, "note-editor", tt)
	a.NoteEditor.Open.Set(false)
	tt.Advance(100 * time.Millisecond)

	// 空弹窗 + 校验失败
	a.OpenEditor(a.Today.Peek(), "")
	a.SaveEditor()
	tt.Advance(100 * time.Millisecond)
	snap(t, dir, "editor-error", tt)
	a.Editor.Open.Set(false)
	tt.Advance(100 * time.Millisecond)

	// 首次启动引导
	st := a.Settings.Peek()
	st.UserName, st.Onboarded = "", false
	a.Settings.Set(st)
	a.Onboarding.Open.Set(true)
	tt.Advance(100 * time.Millisecond)
	snap(t, dir, "onboarding", tt)
	a.Onboarding.Open.Set(false)
	st = a.Settings.Peek()
	st.UserName, st.Onboarded = "小明", true
	a.Settings.Set(st)
	tt.Advance(100 * time.Millisecond)

	// 窄窗口
	tt.Resize(900, 620)
	gotoPage(tt, a, "/study")
	snap(t, dir, "study-narrow", tt)

	// 高窗口：整页设置
	tt.Resize(1100, 1500)
	gotoPage(tt, a, "/settings")
	snap(t, dir, "settings-tall", tt)

	// 英文界面：换语言后整棵视图重建一次，和真实应用里换语言的行为一致，
	// 所以这里换完语言再开一个新的测试器。
	useLocale(t, "en")
	ttEn := ui.NewTester(func() { Root(a) }, 1200, 1400)
	ttEn.Advance(300 * time.Millisecond)
	for _, p := range []struct{ path, name string }{
		{"/", "en-home"},
		{"/study", "en-study"},
		{"/notes", "en-notes"},
		{"/todo", "en-todo"},
		{"/settings", "en-settings"},
	} {
		gotoPage(ttEn, a, p.path)
		snap(t, dir, p.name, ttEn)
	}
	useLocale(t, "")

	t.Logf("预览图写到 %s", dir)
}

// gotoPage 切到某个页面，并等切换动画走完。
func gotoPage(tt *ui.Tester, a *app.App, path string) {
	if a.Router.Path() != path {
		a.Router.Push(path)
	}
	tt.Advance(400 * time.Millisecond)
}

// snap 走一帧再截图，顺便让提示气泡消失，别挡住画面。
func snap(t *testing.T, dir, name string, tt *ui.Tester) {
	t.Helper()
	tt.Advance(5 * time.Second)

	img := tt.Image()
	path := filepath.Join(dir, name+".png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("创建 %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("写 PNG: %v", err)
	}
	t.Logf("%s (%d×%d)", path, img.Bounds().Dx(), img.Bounds().Dy())
}
