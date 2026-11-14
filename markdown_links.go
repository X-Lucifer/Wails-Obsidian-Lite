package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ResolveMarkdownLink resolves a local link without reading or replacing an open document.
// The caller separates query strings and fragments before passing the target here.
func (a *App) ResolveMarkdownLink(sourcePath, target string) (string, error) {
	path, err := markdownLinkPath(target)
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", errors.New("内部链接没有指定文件")
	}

	path = filepath.FromSlash(path)
	if !filepath.IsAbs(path) {
		if sourcePath == "" || !filepath.IsAbs(sourcePath) {
			return "", errors.New("当前文档尚未关联本地文件，无法定位相对链接")
		}
		path = filepath.Join(filepath.Dir(sourcePath), path)
	}
	path, err = filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", fmt.Errorf("无法定位内部链接：%w", err)
	}

	candidates := []string{path}
	if filepath.Ext(path) == "" {
		candidates = []string{path + ".md", path + ".markdown", path + ".mdx"}
	} else if !isMarkdown(path) {
		return "", errors.New("内部链接只能打开 .md、.markdown 或 .mdx 文件")
	}

	for _, candidate := range candidates {
		info, statErr := os.Stat(candidate)
		if errors.Is(statErr, os.ErrNotExist) {
			continue
		}
		if statErr != nil {
			return "", fmt.Errorf("无法访问内部链接文件：%w", statErr)
		}
		if info.IsDir() {
			if len(candidates) == 1 {
				return "", errors.New("内部链接目标是文件夹，请指定 Markdown 文件")
			}
			continue
		}
		return candidate, nil
	}
	return "", fmt.Errorf("未找到内部链接对应的 Markdown 文件：%s", target)
}

func markdownLinkPath(target string) (string, error) {
	if !strings.HasPrefix(strings.ToLower(target), "file:") {
		path, err := url.PathUnescape(target)
		if err != nil {
			return "", fmt.Errorf("内部链接路径编码无效：%w", err)
		}
		return path, nil
	}

	location, err := url.Parse(target)
	if err != nil {
		return "", fmt.Errorf("本地文件链接无效：%w", err)
	}
	if location.User != nil || (location.Host != "" && !strings.EqualFold(location.Host, "localhost")) {
		return "", errors.New("内部链接只支持本地 file: URL")
	}
	path := location.Path
	if location.Opaque != "" {
		path, err = url.PathUnescape(location.Opaque)
		if err != nil {
			return "", fmt.Errorf("内部链接路径编码无效：%w", err)
		}
	}
	// Windows file URLs use /C:/... while filesystem paths use C:/....
	if runtime.GOOS == "windows" && len(path) >= 3 && path[0] == '/' && path[2] == ':' {
		path = path[1:]
	}
	if !filepath.IsAbs(filepath.FromSlash(path)) {
		return "", errors.New("file: URL 必须指定本地绝对路径")
	}
	return path, nil
}
