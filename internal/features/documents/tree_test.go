package documents

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// buildTestTree 在临时目录里造一棵固定的测试文稿树，返回根路径。
//
// 树里包含大小写不同的文件夹、嵌套目录、Markdown 与非 Markdown 文件、
// 以及隐藏文件与隐藏文件夹，便于一次覆盖排序、过滤与深度。
func buildTestTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "alpha", "a.md"), "# a")
	writeTestFile(t, filepath.Join(root, "alpha", "b.txt"), "b")
	writeTestFile(t, filepath.Join(root, "Beta", "deep", "c.md"), "# c")
	writeTestFile(t, filepath.Join(root, "note.txt"), "note")
	writeTestFile(t, filepath.Join(root, "readme.markdown"), "# readme")
	writeTestFile(t, filepath.Join(root, "zeta.md"), "# z")
	writeTestFile(t, filepath.Join(root, ".hidden.md"), "hidden")
	writeTestFile(t, filepath.Join(root, ".hidden", "secret.md"), "secret")
	if err := os.MkdirAll(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatalf("创建空文件夹: %v", err)
	}
	return root
}

// writeTestFile 创建文件与必要的父目录，并写入内容。
func writeTestFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("创建目录 %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写入测试文件 %s: %v", path, err)
	}
}

// childNames 返回节点的子节点名字列表。
func childNames(node Node) []string {
	names := make([]string, 0, len(node.Children))
	for _, child := range node.Children {
		names = append(names, child.Name)
	}
	return names
}

// findChild 按名字找直接子节点，找不到返回 nil。
func findChild(node Node, name string) *Node {
	for index := range node.Children {
		if node.Children[index].Name == name {
			return &node.Children[index]
		}
	}
	return nil
}

// countNodes 统计树里的节点总数（含根）。
func countNodes(node Node) int {
	total := 1
	for _, child := range node.Children {
		total += countNodes(child)
	}
	return total
}

// TestScanOrderAndFilter 验证默认限制下的排序（文件夹在前、名字不区分大小写）
// 与 Markdown 过滤、隐藏条目跳过。
func TestScanOrderAndFilter(t *testing.T) {
	rootPath := buildTestTree(t)
	root, err := Scan(rootPath, DefaultLimits())
	if err != nil {
		t.Fatalf("Scan 出错: %v", err)
	}

	if !root.IsDir {
		t.Error("根节点应该是文件夹")
	}
	if root.Depth != 0 {
		t.Errorf("根节点深度 = %d，期望 0", root.Depth)
	}
	if root.Name != filepath.Base(rootPath) {
		t.Errorf("根节点名字 = %q，期望 %q", root.Name, filepath.Base(rootPath))
	}
	if root.Path != filepath.Clean(rootPath) {
		t.Errorf("根节点路径 = %q，期望 %q", root.Path, filepath.Clean(rootPath))
	}

	wantRootChildren := []string{"alpha", "Beta", "empty", "readme.markdown", "zeta.md"}
	if got := childNames(root); !reflect.DeepEqual(got, wantRootChildren) {
		t.Fatalf("根节点子项 = %v，期望 %v", got, wantRootChildren)
	}

	alpha := findChild(root, "alpha")
	if alpha == nil || alpha.Depth != 1 {
		t.Fatalf("alpha 节点缺失或深度不对: %+v", alpha)
	}
	if want := []string{"a.md"}; !reflect.DeepEqual(childNames(*alpha), want) {
		t.Errorf("alpha 子项 = %v，期望 %v", childNames(*alpha), want)
	}

	beta := findChild(root, "Beta")
	if beta == nil || beta.Depth != 1 {
		t.Fatalf("Beta 节点缺失或深度不对: %+v", beta)
	}
	if want := []string{"deep"}; !reflect.DeepEqual(childNames(*beta), want) {
		t.Errorf("Beta 子项 = %v，期望 %v", childNames(*beta), want)
	}
	deep := findChild(*beta, "deep")
	if deep == nil || deep.Depth != 2 {
		t.Fatalf("deep 节点缺失或深度不对: %+v", deep)
	}
	if want := []string{"c.md"}; !reflect.DeepEqual(childNames(*deep), want) {
		t.Errorf("deep 子项 = %v，期望 %v", childNames(*deep), want)
	}

	for _, child := range root.Children {
		if child.Name == ".hidden" || child.Name == ".hidden.md" {
			t.Errorf("隐藏条目 %q 不应该出现在树里", child.Name)
		}
	}
}

// TestScanIncludesTextFiles 验证 MarkdownOnly 为假时非 Markdown 文件也列出来。
func TestScanIncludesTextFiles(t *testing.T) {
	rootPath := buildTestTree(t)
	limits := DefaultLimits()
	limits.MarkdownOnly = false
	root, err := Scan(rootPath, limits)
	if err != nil {
		t.Fatalf("Scan 出错: %v", err)
	}
	want := []string{"alpha", "Beta", "empty", "note.txt", "readme.markdown", "zeta.md"}
	if got := childNames(root); !reflect.DeepEqual(got, want) {
		t.Fatalf("根节点子项 = %v，期望 %v", got, want)
	}
	alpha := findChild(root, "alpha")
	if alpha == nil {
		t.Fatal("alpha 节点缺失")
	}
	if wantAlpha := []string{"a.md", "b.txt"}; !reflect.DeepEqual(childNames(*alpha), wantAlpha) {
		t.Errorf("alpha 子项 = %v，期望 %v", childNames(*alpha), wantAlpha)
	}
}

// TestScanDepthLimit 验证超过深度限制的子项不会被扫描。
func TestScanDepthLimit(t *testing.T) {
	rootPath := buildTestTree(t)
	limits := DefaultLimits()
	limits.MaxDepth = 1
	root, err := Scan(rootPath, limits)
	if err != nil {
		t.Fatalf("Scan 出错: %v", err)
	}
	wantRootChildren := []string{"alpha", "Beta", "empty", "readme.markdown", "zeta.md"}
	if got := childNames(root); !reflect.DeepEqual(got, wantRootChildren) {
		t.Fatalf("根节点子项 = %v，期望 %v", got, wantRootChildren)
	}
	for _, child := range root.Children {
		if child.IsDir && len(child.Children) != 0 {
			t.Errorf("深度 1 的文件夹 %q 还有子项: %v", child.Name, childNames(child))
		}
	}
}

// TestScanEntryLimit 验证节点总数上限（按先文件夹后文件的顺序深度优先收集）。
func TestScanEntryLimit(t *testing.T) {
	rootPath := buildTestTree(t)
	limits := DefaultLimits()
	limits.MaxEntries = 2
	root, err := Scan(rootPath, limits)
	if err != nil {
		t.Fatalf("Scan 出错: %v", err)
	}
	if total := countNodes(root); total != 3 {
		t.Errorf("节点总数 = %d，期望 3（根 + 2 个节点）", total)
	}
	if wantRootChildren := []string{"alpha"}; !reflect.DeepEqual(childNames(root), wantRootChildren) {
		t.Fatalf("根节点子项 = %v，期望 %v", childNames(root), wantRootChildren)
	}
	alpha := findChild(root, "alpha")
	if alpha == nil {
		t.Fatal("alpha 节点缺失")
	}
	if want := []string{"a.md"}; !reflect.DeepEqual(childNames(*alpha), want) {
		t.Errorf("alpha 子项 = %v，期望 %v", childNames(*alpha), want)
	}
}

// TestScanZeroLimits 验证 Limits 的零值会补上默认深度与节点数
// （MarkdownOnly 为假表示不过滤非 Markdown 文件）。
func TestScanZeroLimits(t *testing.T) {
	rootPath := buildTestTree(t)
	root, err := Scan(rootPath, Limits{})
	if err != nil {
		t.Fatalf("Scan 出错: %v", err)
	}
	want := []string{"alpha", "Beta", "empty", "note.txt", "readme.markdown", "zeta.md"}
	if got := childNames(root); !reflect.DeepEqual(got, want) {
		t.Fatalf("根节点子项 = %v，期望 %v", got, want)
	}
	beta := findChild(root, "Beta")
	if beta == nil {
		t.Fatal("Beta 节点缺失")
	}
	deep := findChild(*beta, "deep")
	if deep == nil || len(deep.Children) != 1 {
		t.Errorf("深度没有被默认值放开: %+v", deep)
	}
}

// TestScanSkipsSymlinks 验证符号链接不会被跟进（避免循环）。
func TestScanSkipsSymlinks(t *testing.T) {
	rootPath := buildTestTree(t)
	linkPath := filepath.Join(rootPath, "linked-dir")
	if err := os.Symlink(filepath.Join(rootPath, "alpha"), linkPath); err != nil {
		t.Skipf("当前环境不能创建符号链接，跳过: %v", err)
	}
	root, err := Scan(rootPath, DefaultLimits())
	if err != nil {
		t.Fatalf("Scan 出错: %v", err)
	}
	for _, child := range root.Children {
		if child.Name == "linked-dir" {
			t.Fatalf("符号链接 %q 不应该出现在树里", child.Name)
		}
	}
}

// TestScanMissingRoot 验证根目录不存在时返回错误。
func TestScanMissingRoot(t *testing.T) {
	rootPath := filepath.Join(t.TempDir(), "not-exist")
	if _, err := Scan(rootPath, DefaultLimits()); err == nil {
		t.Fatal("扫描不存在的目录应该返回错误")
	}
}
