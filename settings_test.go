package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSettingsRoundTrip(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	settings := defaultAppSettings()
	settings.FontFamily = "Microsoft YaHei"
	settings.FontSize = 18
	settings.Theme = "dark"
	settings.ShowWelcome = false
	settings.Shortcuts["newFile"] = "Ctrl+Alt+N"

	validated, err := validateSettings(settings)
	if err != nil {
		t.Fatalf("validate settings: %v", err)
	}
	if err := writeSettingsFile(validated); err != nil {
		t.Fatalf("write settings: %v", err)
	}
	loaded, err := loadSettingsFile()
	if err != nil {
		t.Fatalf("load settings: %v", err)
	}
	if !reflect.DeepEqual(loaded, validated) {
		t.Fatalf("round trip mismatch:\nloaded: %#v\nexpected: %#v", loaded, validated)
	}
}

func TestSettingsMigrateLegacyFontFamily(t *testing.T) {
	settings := defaultAppSettings()
	settings.FontFamily = "microsoft-yahei"

	validated, err := validateSettings(settings)
	if err != nil {
		t.Fatalf("validate settings: %v", err)
	}
	if validated.FontFamily != "Microsoft YaHei" {
		t.Fatalf("unexpected migrated font family: %s", validated.FontFamily)
	}
}

func TestSettingsRejectInvalidFontFamily(t *testing.T) {
	settings := defaultAppSettings()
	settings.FontFamily = "Arial\nshowWelcome=false"

	if _, err := validateSettings(settings); err == nil {
		t.Fatal("expected invalid font family error")
	}
}

func TestSettingsRejectShortcutConflict(t *testing.T) {
	settings := defaultAppSettings()
	settings.Shortcuts["openFile"] = settings.Shortcuts["newFile"]

	_, err := validateSettings(settings)
	if err == nil || !strings.Contains(err.Error(), "快捷键冲突") {
		t.Fatalf("expected shortcut conflict, got %v", err)
	}
}

func TestCanonicalShortcut(t *testing.T) {
	shortcut, err := canonicalShortcut("shift+ctrl+backslash")
	if err != nil {
		t.Fatalf("canonical shortcut: %v", err)
	}
	if shortcut != "Ctrl+Shift+Backslash" {
		t.Fatalf("unexpected shortcut: %s", shortcut)
	}
}
