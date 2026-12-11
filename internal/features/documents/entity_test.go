package documents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestIsMarkdown 覆盖 Markdown 扩展名判断的大小写与近义词情况。
func TestIsMarkdown(t *testing.T) {
	cases := []struct {
		// path 是待判断的路径。
		path string
		// want 是期望结果。
		want bool
	}{
		{path: "note.md", want: true},
		{path: "NOTE.MD", want: true},
		{path: "note.Markdown", want: true},
		{path: "note.markdown", want: true},
		{path: "note.txt", want: false},
		{path: "note", want: false},
		{path: "note.mdx", want: false},
		{path: "", want: false},
		{path: filepath.Join("dir", "a.md"), want: true},
		{path: filepath.Join("dir.md", "file.txt"), want: false},
	}
	for _, testCase := range cases {
		if got := IsMarkdown(testCase.path); got != testCase.want {
			t.Errorf("IsMarkdown(%q) = %v，期望 %v", testCase.path, got, testCase.want)
		}
	}
}

// TestDocumentName 覆盖取文件名与空路径、根目录等情况。
func TestDocumentName(t *testing.T) {
	cases := []struct {
		// path 是待取名的路径。
		path string
		// want 是期望的文件名。
		want string
	}{
		{path: "", want: ""},
		{path: "note.md", want: "note.md"},
		{path: filepath.Join("docs", "note.md"), want: "note.md"},
		{path: filepath.Join("docs", "sub"), want: "sub"},
		{path: filepath.Join("docs", "sub") + string(filepath.Separator), want: "sub"},
	}
	for _, testCase := range cases {
		if got := DocumentName(testCase.path); got != testCase.want {
			t.Errorf("DocumentName(%q) = %q，期望 %q", testCase.path, got, testCase.want)
		}
	}
}

// TestNormalizePath 覆盖相对路径转绝对、清理、空路径报错。
func TestNormalizePath(t *testing.T) {
	absolute, err := NormalizePath("note.md")
	if err != nil {
		t.Fatalf("NormalizePath 相对路径出错: %v", err)
	}
	if !filepath.IsAbs(absolute) {
		t.Errorf("NormalizePath 返回的不是绝对路径: %q", absolute)
	}
	if filepath.Base(absolute) != "note.md" {
		t.Errorf("NormalizePath 文件名变了: %q", absolute)
	}

	cleaned, err := NormalizePath(filepath.Join("a", "..", "b", "c.md"))
	if err != nil {
		t.Fatalf("NormalizePath 清理路径出错: %v", err)
	}
	if filepath.Base(cleaned) != "c.md" || strings.Contains(cleaned, "..") {
		t.Errorf("NormalizePath 没有清理 .. 段: %q", cleaned)
	}

	tempDir := t.TempDir()
	absoluteInput := filepath.Join(tempDir, "vault")
	normalized, err := NormalizePath(absoluteInput)
	if err != nil {
		t.Fatalf("NormalizePath 绝对路径出错: %v", err)
	}
	if normalized != filepath.Clean(absoluteInput) {
		t.Errorf("NormalizePath(%q) = %q，期望 %q", absoluteInput, normalized, filepath.Clean(absoluteInput))
	}

	for _, empty := range []string{"", "   ", "\t\n"} {
		if _, err := NormalizePath(empty); err == nil {
			t.Errorf("NormalizePath(%q) 应该返回错误", empty)
		}
	}
}

// TestDocumentRootName 验证根目录路径也能得到可读的名字。
func TestDocumentRootName(t *testing.T) {
	volume := os.Getenv("SystemDrive")
	if volume == "" {
		t.Skip("当前环境没有 SystemDrive")
	}
	root := volume + string(filepath.Separator)
	if name := DocumentName(root); name == "" {
		t.Errorf("DocumentName(%q) 返回空字符串", root)
	}
}
