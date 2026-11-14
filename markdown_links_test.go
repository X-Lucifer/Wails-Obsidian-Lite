package main

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestResolveMarkdownLink(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "notes", "current.md")
	files := []string{
		"notes/current.md",
		"notes/next.md",
		"notes/sub/child.markdown",
		"notes/中文 文档.md",
		"notes/hash#name.md",
		"notes/hash#question?.md",
		"notes/100%.md",
		"notes/upper.MD",
		"notes/优先.md",
		"notes/优先.markdown",
		"notes/优先.mdx",
		"notes/fallback.markdown",
		"notes/only-mdx.mdx",
		"sibling.md",
	}
	for _, name := range files {
		if runtime.GOOS == "windows" && strings.Contains(name, "?") {
			continue
		}
		writeLinkTestFile(t, filepath.Join(root, filepath.FromSlash(name)))
	}

	absolute := filepath.Join(root, "sibling.md")
	fileURL := localFileURL(absolute)
	encodedURL := localFileURL(filepath.Join(root, "notes", "中文 文档.md"))
	tests := []struct {
		name   string
		source string
		target string
		want   string
	}{
		{"same directory", source, "next.md", "notes/next.md"},
		{"relative clean", source, "./sub/../next.md", "notes/next.md"},
		{"parent directory", source, "../sibling.md", "sibling.md"},
		{"subdirectory", source, "sub/child.markdown", "notes/sub/child.markdown"},
		{"encoded unicode and spaces", source, "%E4%B8%AD%E6%96%87%20%E6%96%87%E6%A1%A3.md", "notes/中文 文档.md"},
		{"unencoded unicode and spaces", source, "中文 文档.md", "notes/中文 文档.md"},
		{"decode percent once", source, "100%25.md", "notes/100%.md"},
		{"encoded hash", source, "hash%23name.md", "notes/hash#name.md"},
		{"case insensitive extension", source, "upper.MD", "notes/upper.MD"},
		{"prefer md", source, "优先", "notes/优先.md"},
		{"fallback markdown", source, "fallback", "notes/fallback.markdown"},
		{"fallback mdx", source, "only-mdx", "notes/only-mdx.mdx"},
		{"absolute", source, absolute, "sibling.md"},
		{"absolute without source", "", absolute, "sibling.md"},
		{"file URL", source, fileURL, "sibling.md"},
		{"file URL without source", "", fileURL, "sibling.md"},
		{"encoded file URL", source, encodedURL, "notes/中文 文档.md"},
		{"percent in file URL", source, localFileURL(filepath.Join(root, "notes", "100%.md")), "notes/100%.md"},
		{"localhost file URL", source, strings.Replace(fileURL, "file:///", "file://localhost/", 1), "sibling.md"},
		{"uppercase file scheme", source, "FILE" + fileURL[4:], "sibling.md"},
	}
	if runtime.GOOS != "windows" {
		tests = append(tests, struct {
			name, source, target, want string
		}{"encoded delimiters", source, "hash%23question%3F.md", "notes/hash#question?.md"})
	}
	app := &App{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := app.ResolveMarkdownLink(tt.source, tt.target)
			if err != nil {
				t.Fatalf("resolve %q: %v", tt.target, err)
			}
			want := filepath.Join(root, filepath.FromSlash(tt.want))
			if got != want {
				t.Fatalf("resolved %q, want %q", got, want)
			}
		})
	}
}

func TestResolveMarkdownLinkErrors(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "current.md")
	writeLinkTestFile(t, source)
	writeLinkTestFile(t, filepath.Join(root, "document.txt"))
	writeLinkTestFile(t, filepath.Join(root, "elsewhere", "unrelated.md"))
	writeLinkTestFile(t, filepath.Join(root, "explicit.md.markdown"))
	if err := os.Mkdir(filepath.Join(root, "directory.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, source, target, message string
	}{
		{"missing source", "", "next.md", "当前文档尚未关联本地文件"},
		{"relative source", "current.md", "next.md", "当前文档尚未关联本地文件"},
		{"missing file", source, "missing.md", "未找到内部链接"},
		{"missing extension candidates", source, "missing", "未找到内部链接"},
		{"do not scan other directories", source, "unrelated", "未找到内部链接"},
		{"do not append to explicit extension", source, "explicit.md", "未找到内部链接"},
		{"non markdown", source, "document.txt", "内部链接只能打开"},
		{"non markdown missing", source, "missing.pdf", "内部链接只能打开"},
		{"directory", source, "directory.md", "内部链接目标是文件夹"},
		{"empty target", source, "", "内部链接没有指定文件"},
		{"invalid escape", source, "invalid%2.md", "路径编码无效"},
		{"remote file URL", source, "file://example.com/path.md", "只支持本地"},
		{"relative file URL", source, "file:next.md", "必须指定本地绝对路径"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := (&App{}).ResolveMarkdownLink(tt.source, tt.target)
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("got path %q and error %v, want error containing %q", got, err, tt.message)
			}
		})
	}
}

func localFileURL(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

func writeLinkTestFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# Link target"), 0o644); err != nil {
		t.Fatal(err)
	}
}
