package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadMarkdownImage(t *testing.T) {
	workspace := t.TempDir()
	source := filepath.Join(workspace, "notes", "document.md")
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><rect width="20" height="20"/></svg>`)
	imagePath := filepath.Join(workspace, "assets", "图 片#1.SVG")
	if err := os.MkdirAll(filepath.Dir(imagePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(imagePath, svg, 0o644); err != nil {
		t.Fatal(err)
	}
	want := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg)
	for _, tt := range []struct {
		name, target string
	}{
		{"document relative", "../assets/图%20片%231.SVG"},
		{"workspace fallback", "assets/图%20片%231.SVG"},
		{"workspace relative", "/assets/图%20片%231.SVG"},
		{"absolute", strings.ReplaceAll(filepath.ToSlash(imagePath), "#", "%23")},
		{"file URL", localFileURL(imagePath)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := workspace
			if tt.name == "absolute" {
				root = ""
			}
			got, err := (&App{}).ReadMarkdownImage(source, tt.target, root)
			if err != nil || got != want {
				t.Fatalf("read %q: got %q, error %v", tt.target, got, err)
			}
		})
	}

	// An identically named document-local attachment takes priority over the workspace fallback.
	nearby := filepath.Join(filepath.Dir(source), "assets", filepath.Base(imagePath))
	if err := os.MkdirAll(filepath.Dir(nearby), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nearby, append(svg, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := (&App{}).ReadMarkdownImage(source, "assets/图%20片%231.SVG", workspace)
	if expected := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(append(svg, '\n')); err != nil || got != expected {
		t.Fatalf("read document relative: got %q, error %v", got, err)
	}
	outside := filepath.Join(t.TempDir(), "document.md")
	if got, err := (&App{}).ReadMarkdownImage(outside, "assets/图%20片%231.SVG", workspace); got != "" || err == nil {
		t.Fatalf("workspace fallback used outside its folder: got %q, error %v", got, err)
	}
}

func TestReadMarkdownImageErrors(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "document.md")
	if err := os.Mkdir(filepath.Join(root, "directory.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	large := filepath.Join(root, "large.png")
	if err := os.WriteFile(large, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(large, maxMarkdownImageSize+1); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, source, target, message string
	}{
		{"missing image", source, "missing.jpg", "未找到图片"},
		{"format", source, "document.md", "不支持此图片格式"},
		{"missing source", "", "relative.png", "当前文档尚未关联本地文件"},
		{"invalid source", filepath.Join(root, "document.txt"), "relative.png", "当前文档尚未关联本地文件"},
		{"directory", source, "directory.png", "普通文件"},
		{"too large", source, "large.png", "20 MiB"},
		{"UNC", source, `\\example.invalid\share\example.svg`, "只支持本机"},
		{"encoded UNC", source, "%5C%5Cexample.invalid%5Cshare%5Cexample.svg", "只支持本机"},
		{"remote file URL", source, "file://example.invalid/example.png", "只支持本地"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := (&App{}).ReadMarkdownImage(tt.source, tt.target, root); got != "" || err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("read %q: got %q, error %v, want %q", tt.target, got, err, tt.message)
			}
		})
	}
}
