package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const maxFileSize = 8 * 1024 * 1024

type App struct {
	dialogs    *application.DialogManager
	window     application.Window
	launchPath string
}

type FileNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	IsDir    bool       `json:"isDir"`
	Children []FileNode `json:"children,omitempty"`
}

type OpenedFile struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Content string `json:"content"`
}

type OpenedFolder struct {
	Root FileNode    `json:"root"`
	File *OpenedFile `json:"file,omitempty"`
}

type ApplicationInfo struct {
	Version string `json:"version"`
}

func newApp(dialogs *application.DialogManager, window application.Window) *App {
	return &App{dialogs: dialogs, window: window, launchPath: findLaunchMarkdown(os.Args[1:])}
}

func (a *App) GetApplicationInfo() ApplicationInfo {
	return ApplicationInfo{Version: currentExecutableVersion()}
}

func (a *App) GetSystemFonts() ([]string, error) {
	return systemFontFamilies()
}

func (a *App) GetLaunchMarkdownFile() (*OpenedFile, error) {
	if a.launchPath == "" {
		return nil, nil
	}
	return readMarkdown(a.launchPath)
}

func (a *App) OpenMarkdownFile() (*OpenedFile, error) {
	path, err := a.dialogs.OpenFile().
		SetTitle("打开 Markdown 文件").
		AddFilter("Markdown", "*.md;*.markdown;*.mdx").
		AttachToWindow(a.window).
		PromptForSingleSelection()
	path, err = normalizeDialogResult(path, err)
	if err != nil || path == "" {
		return nil, err
	}
	return readMarkdown(path)
}

func (a *App) CreateMarkdownFile(defaultDirectory string) (*OpenedFile, error) {
	dialog := a.dialogs.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:                "新建 Markdown 文件",
		Filename:             "未命名.md",
		Filters:              []application.FileFilter{{DisplayName: "Markdown", Pattern: "*.md;*.markdown"}},
		CanCreateDirectories: true,
		Window:               a.window,
	})
	if info, err := os.Stat(defaultDirectory); err == nil && info.IsDir() {
		dialog.SetDirectory(defaultDirectory)
	}

	path, err := normalizeDialogResult(dialog.PromptForSingleSelection())
	if err != nil || path == "" {
		return nil, err
	}
	if filepath.Ext(path) == "" {
		path += ".md"
	}
	if !isMarkdown(path) {
		return nil, errors.New("新文件必须使用 .md 或 .markdown 扩展名")
	}
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		return nil, err
	}
	return readMarkdown(path)
}

func (a *App) OpenMarkdownFolder() (*OpenedFolder, error) {
	path, err := normalizeDialogResult(a.dialogs.OpenFile().
		SetTitle("打开 Markdown 文件夹").
		CanChooseFiles(false).
		CanChooseDirectories(true).
		AttachToWindow(a.window).
		PromptForSingleSelection())
	if err != nil || path == "" {
		return nil, err
	}
	root, err := buildTree(path, 0)
	if err != nil {
		return nil, err
	}
	result := &OpenedFolder{Root: root}
	if first := firstMarkdown(root); first != "" {
		result.File, _ = readMarkdown(first)
	}
	return result, nil
}

func (a *App) ReadMarkdownFile(path string) (*OpenedFile, error) {
	return readMarkdown(path)
}

func (a *App) SaveMarkdownFile(path, content string) error {
	if !isMarkdown(path) {
		return errors.New("只能保存 Markdown 文件")
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("目标路径不是文件")
	}
	return os.WriteFile(path, []byte(content), info.Mode())
}

func normalizeDialogResult(path string, err error) (string, error) {
	// Wails 3.1.0 returns its internal Windows dialog cancellation error directly.
	// As on other platforms, dismissing the picker should not report a failure.
	if err != nil && err.Error() == "cancelled by user" {
		return "", nil
	}
	return path, err
}

func readMarkdown(path string) (*OpenedFile, error) {
	if !isMarkdown(path) {
		return nil, errors.New("请选择 Markdown 文件")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxFileSize {
		return nil, errors.New("文件过大, 无法打开")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return &OpenedFile{Name: filepath.Base(path), Path: path, Content: string(data)}, nil
}

func buildTree(path string, depth int) (FileNode, error) {
	node := FileNode{Name: filepath.Base(path), Path: path, IsDir: true, Children: []FileNode{}}
	if depth > 12 {
		return node, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return node, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" {
			continue
		}
		fullPath := filepath.Join(path, name)
		if entry.IsDir() {
			child, childErr := buildTree(fullPath, depth+1)
			if childErr == nil && len(child.Children) > 0 {
				node.Children = append(node.Children, child)
			}
		} else if isMarkdown(name) {
			node.Children = append(node.Children, FileNode{Name: name, Path: fullPath})
		}
	}
	sort.Slice(node.Children, func(i, j int) bool {
		if node.Children[i].IsDir != node.Children[j].IsDir {
			return node.Children[i].IsDir
		}
		return strings.ToLower(node.Children[i].Name) < strings.ToLower(node.Children[j].Name)
	})
	return node, nil
}

func firstMarkdown(node FileNode) string {
	if !node.IsDir {
		return node.Path
	}
	for _, child := range node.Children {
		if path := firstMarkdown(child); path != "" {
			return path
		}
	}
	return ""
}

func isMarkdown(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".markdown" || ext == ".mdx"
}

func findLaunchMarkdown(args []string) string {
	for _, arg := range args {
		if !isMarkdown(arg) {
			continue
		}
		path, err := filepath.Abs(arg)
		if err == nil {
			return path
		}
		return arg
	}
	return ""
}
