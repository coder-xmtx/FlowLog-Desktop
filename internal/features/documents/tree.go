package documents

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 扫描的默认规模：深度 8 层、最多 2000 个节点，避免超大文件夹把界面拖慢。
const (
	// defaultMaxDepth 是不指定深度限制时使用的深度。
	defaultMaxDepth = 8
	// defaultMaxEntries 是不指定节点数限制时使用的节点数。
	defaultMaxEntries = 2000
)

// Node 是文稿树里的一个节点：文件或文件夹。
//
// 树是值类型，扫描完就是一份快照，界面只读；需要更新时重新扫描并替换整棵树。
type Node struct {
	// Path 是节点的绝对路径。
	Path string
	// Name 是显示名（文件名或文件夹名，不含目录）。
	Name string
	// IsDir 表示这是一个文件夹。
	IsDir bool
	// Children 是子节点；文件没有子节点，空文件夹是空切片。
	Children []Node
	// Depth 是相对扫描根的深度，根节点为 0。
	Depth int
}

// Limits 限制一次扫描的规模，避免大文件夹拖慢界面。
type Limits struct {
	// MaxDepth 是最大深度（根为 0，直接子节点为 1）；小于等于 0 时用默认值 8。
	MaxDepth int
	// MaxEntries 是除根节点外最多收集的节点数；小于等于 0 时用默认值 2000。
	MaxEntries int
	// MarkdownOnly 为真时只列出 .md / .markdown 文件（文件夹始终列出）。
	MarkdownOnly bool
}

// DefaultLimits 返回默认限制：深度 8、最多 2000 个节点、只列 Markdown 文件。
func DefaultLimits() Limits {
	return Limits{MaxDepth: defaultMaxDepth, MaxEntries: defaultMaxEntries, MarkdownOnly: true}
}

// normalized 补齐零值字段，让调用方可以只关心想改的限制项。
func (l Limits) normalized() Limits {
	if l.MaxDepth <= 0 {
		l.MaxDepth = defaultMaxDepth
	}
	if l.MaxEntries <= 0 {
		l.MaxEntries = defaultMaxEntries
	}
	return l
}

// Scan 递归扫描一个目录，返回以 root 为根的树。
//
// 参数 root 是扫描的根目录；limits 限制深度、节点数与是否只列 Markdown。
//
// 排序规则：同一层先文件夹后文件，名字按不区分大小写升序。隐藏条目（名字以
// "." 开头）与符号链接一律跳过，避免把缓存目录与循环链接带进树里；子目录
// 读取失败时静默跳过那一条，不打断整次扫描。根目录本身读不了时返回错误。
// 函数只做磁盘读取、不碰界面状态，可以在 goroutine 里调用。
func Scan(root string, limits Limits) (Node, error) {
	normalizedRoot, err := NormalizePath(root)
	if err != nil {
		return Node{}, fmt.Errorf("扫描文稿目录: %w", err)
	}
	resolved := limits.normalized()
	node := emptyRoot(normalizedRoot)
	budget := &scanBudget{remaining: resolved.MaxEntries}
	if err := scanDirectory(node, resolved, budget); err != nil {
		return Node{}, fmt.Errorf("读取文稿目录 %s: %w", normalizedRoot, err)
	}
	return *node, nil
}

// emptyRoot 构造一个还没有子节点的目录节点，用于扫描完成前先显示根。
//
// 参数 dir 是目录的绝对路径。
func emptyRoot(dir string) *Node {
	return &Node{Path: dir, Name: DocumentName(dir), IsDir: true, Depth: 0, Children: []Node{}}
}

// scanBudget 记录这次扫描还剩多少个节点额度。
type scanBudget struct {
	// remaining 是还可以收集的节点数。
	remaining int
}

// scanDirectory 读取 node 目录并填好 Children；返回根目录的读取错误。
//
// 参数 node 是当前目录节点；limits 是扫描限制；budget 是剩余节点额度。
// 子目录读取失败会被静默跳过，所以返回的错误只会来自调用方需要感知的
// 根目录。
func scanDirectory(node *Node, limits Limits, budget *scanBudget) error {
	entries, err := os.ReadDir(node.Path)
	if err != nil {
		return err
	}
	sortEntries(entries)
	for _, entry := range entries {
		if budget.remaining <= 0 {
			break
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		// 符号链接可能指向目录或死链，一律跳过：既避免循环，也避免扫出
		// 目标不在树里的条目。
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		isDirectory := entry.IsDir()
		if !isDirectory && limits.MarkdownOnly && !IsMarkdown(name) {
			continue
		}
		child := Node{
			Path:     filepath.Join(node.Path, name),
			Name:     name,
			IsDir:    isDirectory,
			Children: []Node{},
			Depth:    node.Depth + 1,
		}
		budget.remaining--
		if isDirectory && child.Depth < limits.MaxDepth {
			if err := scanDirectory(&child, limits, budget); err != nil {
				// 读不了的子目录静默跳过，不打断整次扫描。
				continue
			}
		}
		node.Children = append(node.Children, child)
	}
	return nil
}

// sortEntries 就地排序目录项：文件夹在前，再按不区分大小写的名字升序。
//
// 参数 entries 是 os.ReadDir 返回的目录项。
func sortEntries(entries []os.DirEntry) {
	sort.SliceStable(entries, func(left, right int) bool {
		leftDir, rightDir := entries[left].IsDir(), entries[right].IsDir()
		if leftDir != rightDir {
			return leftDir
		}
		leftName := strings.ToLower(entries[left].Name())
		rightName := strings.ToLower(entries[right].Name())
		if leftName != rightName {
			return leftName < rightName
		}
		return entries[left].Name() < entries[right].Name()
	})
}
