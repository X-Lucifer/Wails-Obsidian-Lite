package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const settingsDirectoryName = "Obsidian-Lite"

var settingsMu sync.Mutex

type AppSettings struct {
	FontFamily  string            `json:"fontFamily"`
	FontSize    int               `json:"fontSize"`
	Theme       string            `json:"theme"`
	ShowWelcome bool              `json:"showWelcome"`
	Shortcuts   map[string]string `json:"shortcuts"`
}

var legacyFontFamilies = map[string]string{
	"segoe-ui": "Segoe UI", "microsoft-yahei": "Microsoft YaHei",
	"simsun": "SimSun", "cascadia-code": "Cascadia Code",
}

var defaultShortcuts = map[string]string{
	"newFile": "Ctrl+N", "openFile": "Ctrl+O", "openFolder": "Ctrl+Shift+O",
	"save": "Ctrl+S", "closeFile": "Ctrl+W", "viewSource": "Ctrl+1",
	"viewPreview": "Ctrl+2", "viewSplit": "Ctrl+3", "toggleSidebar": "Ctrl+Backslash",
	"toggleOutline": "Ctrl+Shift+Backslash", "bold": "Ctrl+B", "italic": "Ctrl+I",
	"insertLink": "Ctrl+K", "inlineCode": "Ctrl+Backtick", "heading1": "Ctrl+Alt+1",
	"heading2": "Ctrl+Alt+2", "heading3": "Ctrl+Alt+3", "orderedList": "Ctrl+Shift+7",
	"unorderedList": "Ctrl+Shift+8", "codeBlock": "Ctrl+Shift+K", "find": "Ctrl+F",
	"undo": "Ctrl+Z", "redo": "Ctrl+Y", "showShortcuts": "F1",
	"openSettings": "Ctrl+,", "toggleZen": "F11",
}

func defaultAppSettings() AppSettings {
	return AppSettings{
		FontFamily:  "system",
		FontSize:    16,
		Theme:       "system",
		ShowWelcome: true,
		Shortcuts:   cloneShortcuts(defaultShortcuts),
	}
}

func cloneShortcuts(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func (a *App) GetDefaultSettings() AppSettings {
	return defaultAppSettings()
}

func (a *App) GetSettings() AppSettings {
	settingsMu.Lock()
	defer settingsMu.Unlock()

	settings, err := loadSettingsFile()
	if err == nil {
		return settings
	}

	settings = defaultAppSettings()
	_ = writeSettingsFile(settings)
	return settings
}

func (a *App) SaveSettings(settings AppSettings) (AppSettings, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()

	validated, err := validateSettings(settings)
	if err != nil {
		return AppSettings{}, err
	}
	if err := writeSettingsFile(validated); err != nil {
		return AppSettings{}, err
	}
	return validated, nil
}

func settingsPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, settingsDirectoryName, "settings.ini"), nil
}

func loadSettingsFile() (AppSettings, error) {
	path, err := settingsPath()
	if err != nil {
		return AppSettings{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return AppSettings{}, err
	}
	defer file.Close()

	settings := defaultAppSettings()
	section := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		switch section {
		case "appearance":
			switch strings.ToLower(key) {
			case "fontfamily":
				settings.FontFamily = value
			case "fontsize":
				if size, parseErr := strconv.Atoi(value); parseErr == nil {
					settings.FontSize = size
				}
			case "theme":
				settings.Theme = value
			case "showwelcome":
				if show, parseErr := strconv.ParseBool(value); parseErr == nil {
					settings.ShowWelcome = show
				}
			}
		case "shortcuts":
			if _, known := defaultShortcuts[key]; known {
				settings.Shortcuts[key] = value
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return AppSettings{}, err
	}
	return validateSettings(settings)
}

func validateSettings(settings AppSettings) (AppSettings, error) {
	fontFamily := strings.TrimSpace(settings.FontFamily)
	if migrated, exists := legacyFontFamilies[strings.ToLower(fontFamily)]; exists {
		fontFamily = migrated
	}
	if fontFamily == "" || len(fontFamily) > 256 || strings.ContainsAny(fontFamily, "\r\n\x00") {
		return AppSettings{}, errors.New("字体名称无效")
	}
	if settings.FontSize < 12 || settings.FontSize > 24 {
		return AppSettings{}, errors.New("字体大小必须在 12 到 24 之间")
	}
	if settings.Theme != "system" && settings.Theme != "light" && settings.Theme != "dark" {
		return AppSettings{}, errors.New("不支持的主题选项")
	}

	validated := settings
	validated.FontFamily = fontFamily
	validated.Shortcuts = make(map[string]string, len(defaultShortcuts))
	used := make(map[string]string, len(defaultShortcuts))
	for action, fallback := range defaultShortcuts {
		shortcut := strings.TrimSpace(settings.Shortcuts[action])
		if shortcut == "" {
			shortcut = fallback
		}
		canonical, err := canonicalShortcut(shortcut)
		if err != nil {
			return AppSettings{}, fmt.Errorf("快捷键 %s 无效: %w", action, err)
		}
		lookup := strings.ToLower(canonical)
		if previous, exists := used[lookup]; exists {
			return AppSettings{}, fmt.Errorf("快捷键冲突: %s 与 %s 都使用 %s", previous, action, canonical)
		}
		used[lookup] = action
		validated.Shortcuts[action] = canonical
	}
	return validated, nil
}

func canonicalShortcut(value string) (string, error) {
	parts := strings.Split(value, "+")
	modifiers := map[string]bool{}
	key := ""
	for _, raw := range parts {
		part := strings.TrimSpace(raw)
		switch strings.ToLower(part) {
		case "ctrl", "control":
			modifiers["Ctrl"] = true
		case "alt":
			modifiers["Alt"] = true
		case "shift":
			modifiers["Shift"] = true
		case "meta", "win", "cmd":
			modifiers["Meta"] = true
		case "":
			return "", errors.New("包含空按键")
		default:
			if key != "" {
				return "", errors.New("只能包含一个实际按键")
			}
			key = canonicalKey(part)
		}
	}
	if key == "" {
		return "", errors.New("必须包含一个实际按键")
	}
	result := make([]string, 0, 5)
	for _, modifier := range []string{"Ctrl", "Alt", "Shift", "Meta"} {
		if modifiers[modifier] {
			result = append(result, modifier)
		}
	}
	return strings.Join(append(result, key), "+"), nil
}

func canonicalKey(value string) string {
	known := map[string]string{
		"\\": "Backslash", "backslash": "Backslash", "`": "Backtick", "backtick": "Backtick",
		" ": "Space", "space": "Space", "escape": "Escape", "esc": "Escape",
	}
	if key, ok := known[strings.ToLower(value)]; ok {
		return key
	}
	if len(value) == 1 {
		return strings.ToUpper(value)
	}
	return strings.ToUpper(value[:1]) + strings.ToLower(value[1:])
}

func writeSettingsFile(settings AppSettings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}

	var builder strings.Builder
	builder.WriteString("; Obsidian-Lite settings. Managed by the application.\n")
	builder.WriteString("[Appearance]\n")
	fmt.Fprintf(&builder, "fontFamily=%s\nfontSize=%d\ntheme=%s\nshowWelcome=%t\n\n", settings.FontFamily, settings.FontSize, settings.Theme, settings.ShowWelcome)
	builder.WriteString("[Shortcuts]\n")
	keys := make([]string, 0, len(settings.Shortcuts))
	for key := range settings.Shortcuts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&builder, "%s=%s\n", key, settings.Shortcuts[key])
	}

	temporary, err := os.CreateTemp(directory, "settings-*.tmp")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err = temporary.WriteString(builder.String()); err != nil {
		temporary.Close()
		return err
	}
	if err = temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err = temporary.Close(); err != nil {
		return err
	}
	_ = os.Remove(path)
	return os.Rename(temporaryPath, path)
}
