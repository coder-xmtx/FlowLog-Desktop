// Package documents 实现文稿模式（Markdown）的数据层：默认文稿目录与仓库
// 文件夹的文件树扫描，仓库与已链接文件的持久化，以及编辑中的文稿状态与
// 保存、另存为、链接等动作。
//
// 界面（侧边栏文件树、编辑器、阅读视图）在第二阶段实现；本包只提供 service
// 的公开信号与动作。所有磁盘读写与文件对话框都在后台 goroutine 里完成，
// 结果通过注入的 post 回到主线程，界面线程不与磁盘打交道。
package documents

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// Vault 是用户添加的一个仓库（外部文件夹），类似 Obsidian 的 vault。
//
// 仓库只记录文件夹路径，不复制或移动里面的文件；删除仓库记录也不会删除
// 磁盘上的文件。
type Vault struct {
	// ID 是随机十六进制主键。
	ID string `json:"id"`
	// Path 是仓库目录的绝对路径。
	Path string `json:"path"`
	// Name 是侧边栏显示的名字，默认取目录名。
	Name string `json:"name"`
	// AddedAt 是添加为仓库的时刻。
	AddedAt time.Time `json:"addedAt"`
}

// LinkedFile 是链接到 FlowLog 的外部单个 Markdown 文件。
//
// 链接只记录文件路径，不复制文件内容；重启应用后仍然出现在「已链接文件」
// 列表里，文件本身仍由用户自己的目录管理。
type LinkedFile struct {
	// ID 是随机十六进制主键。
	ID string `json:"id"`
	// Path 是文件的绝对路径。
	Path string `json:"path"`
	// AddedAt 是链接进来的时刻。
	AddedAt time.Time `json:"addedAt"`
	// LastOpenedAt 是最近一次在 FlowLog 里打开的时刻，零值表示还没打开过。
	LastOpenedAt time.Time `json:"lastOpenedAt"`
}

// OpenFile 是编辑中的文稿状态；没有打开文稿时所有字段为空值。
//
// 这个类型是可比较的值类型，信号可以直接按值比较；修改时先取一份副本、
// 改副本再 Set，避免界面拿到正在被改的旧值。
type OpenFile struct {
	// Path 是文稿的绝对路径；空字符串表示当前没有打开任何文稿。
	Path string
	// Name 是显示用的文件名（不含目录）。
	Name string
	// Content 是编辑器里的当前内容。
	Content string
	// Dirty 表示内容还没写回磁盘。
	Dirty bool
	// External 为真表示文件既不在默认文稿目录里、也不在任何一个已添加的仓库里。
	External bool
}

// Document 是从磁盘读出来的一篇文稿。
type Document struct {
	// Path 是文稿的绝对路径。
	Path string
	// Name 是显示用的文件名（不含目录）。
	Name string
	// Content 是文件内容。
	Content string
}

// IsMarkdown 报告路径是不是 Markdown 文件。
//
// 参数 path 是文件路径或文件名；扩展名为 .md 或 .markdown（不区分大小写）
// 时返回 true。
func IsMarkdown(path string) bool {
	extension := strings.ToLower(filepath.Ext(path))
	return extension == ".md" || extension == ".markdown"
}

// DocumentName 返回路径对应的文件名（不含目录）。
//
// 参数 path 是要取名字的路径；空路径返回空字符串，根目录之类的路径原样
// 返回（清理后的形式），方便直接当仓库名显示。
func DocumentName(path string) string {
	if path == "" {
		return ""
	}
	cleaned := filepath.Clean(path)
	name := filepath.Base(cleaned)
	if name == "." || name == string(filepath.Separator) {
		return cleaned
	}
	return name
}

// NormalizePath 把路径规范成绝对路径，并清理多余的分隔符与 . / .. 段。
//
// 参数 path 可以是相对路径；只含空白或为空时返回错误，避免把当前目录
// 误当成文稿路径。
func NormalizePath(path string) (string, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return "", errors.New("路径为空")
	}
	absolute, err := filepath.Abs(trimmed)
	if err != nil {
		return "", fmt.Errorf("解析路径 %s: %w", path, err)
	}
	return filepath.Clean(absolute), nil
}
