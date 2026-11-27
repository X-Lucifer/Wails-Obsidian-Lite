package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxMarkdownImageSize = 20 * 1024 * 1024

var markdownImageTypes = map[string]string{
	".svg":  "image/svg+xml",
	".png":  "image/png",
	".apng": "image/apng",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".jfif": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
	".avif": "image/avif",
}

// ReadMarkdownImage loads a supported local image for an img element in the preview.
// The target excludes any query string and fragment.
func (a *App) ReadMarkdownImage(sourcePath, target, workspaceRoot string) (string, error) {
	sourcePath = filepath.FromSlash(sourcePath)
	if !filepath.IsAbs(sourcePath) || isNetworkImagePath(sourcePath) || !isMarkdown(sourcePath) {
		return "", errors.New("当前文档尚未关联本地文件，无法定位图片")
	}
	path, err := markdownLinkPath(target)
	if err != nil {
		return "", err
	}
	path = filepath.FromSlash(path)
	if isNetworkImagePath(path) {
		return "", errors.New("图片链接只支持本机路径")
	}
	imageType, supported := markdownImageTypes[strings.ToLower(filepath.Ext(path))]
	if !supported {
		return "", errors.New("不支持此图片格式")
	}

	paths, err := markdownImagePaths(sourcePath, target, path, workspaceRoot)
	if err != nil {
		return "", err
	}
	for _, candidate := range paths {
		data, err := readMarkdownImageFile(candidate)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("无法读取图片：%w", err)
		}
		return "data:" + imageType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
	}
	return "", fmt.Errorf("未找到图片：%s", target)
}

func markdownImagePaths(sourcePath, target, path, workspaceRoot string) ([]string, error) {
	workspaceRoot = filepath.FromSlash(workspaceRoot)
	useWorkspace := false
	if filepath.IsAbs(workspaceRoot) && !isNetworkImagePath(workspaceRoot) {
		relativeSource, err := filepath.Rel(workspaceRoot, sourcePath)
		useWorkspace = err == nil && relativeSource != "." && filepath.IsLocal(relativeSource)
	}
	volume := filepath.VolumeName(path)
	if filepath.Separator == '\\' && strings.Contains(path[len(volume):], ":") {
		return nil, errors.New("图片路径无效")
	}
	if volume == "" && os.IsPathSeparator(path[0]) && !strings.HasPrefix(strings.ToLower(target), "file:") && useWorkspace {
		relative := filepath.Clean(string(filepath.Separator) + path[1:])[1:]
		return []string{filepath.Join(workspaceRoot, relative)}, nil
	}
	if filepath.IsAbs(path) {
		return []string{filepath.Clean(path)}, nil
	}
	if volume != "" || os.IsPathSeparator(path[0]) {
		return nil, errors.New("图片路径必须包含完整的绝对路径，或相对于文档目录")
	}
	directory := filepath.Dir(sourcePath)
	paths := []string{filepath.Join(directory, path)}
	if useWorkspace && filepath.IsLocal(path) && directory != workspaceRoot {
		paths = append(paths, filepath.Join(workspaceRoot, path))
	}
	return paths, nil
}

func isNetworkImagePath(path string) bool {
	return len(path) >= 2 && (path[0] == '\\' || path[0] == '/') && (path[1] == '\\' || path[1] == '/')
}

func readMarkdownImageFile(path string) ([]byte, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if isNetworkImagePath(resolved) {
		return nil, errors.New("图片链接只支持本机路径")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("图片路径必须指向普通文件")
	}
	if info.Size() > maxMarkdownImageSize {
		return nil, errors.New("图片超过 20 MiB")
	}
	file, err := os.Open(resolved)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxMarkdownImageSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxMarkdownImageSize {
		return nil, errors.New("图片超过 20 MiB")
	}
	return data, nil
}
