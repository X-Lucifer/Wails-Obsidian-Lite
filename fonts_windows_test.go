//go:build windows

package main

import (
	"strings"
	"testing"
)

func TestSystemFontFamilies(t *testing.T) {
	families, err := systemFontFamilies()
	if err != nil {
		t.Fatalf("enumerate system fonts: %v", err)
	}
	if len(families) == 0 {
		t.Fatal("expected at least one system font")
	}

	seen := make(map[string]bool, len(families))
	for index, family := range families {
		if family == "" || strings.HasPrefix(family, "@") {
			t.Fatalf("unexpected font family at index %d: %q", index, family)
		}
		lookup := strings.ToLower(family)
		if seen[lookup] {
			t.Fatalf("duplicate font family: %q", family)
		}
		seen[lookup] = true
		if index > 0 && strings.ToLower(families[index-1]) > lookup {
			t.Fatalf("font families are not sorted: %q before %q", families[index-1], family)
		}
	}
}
