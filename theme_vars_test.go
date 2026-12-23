package main

import (
	"regexp"
	"strings"
	"testing"
)

var rootVarPattern = regexp.MustCompile(`(?m)^\s*(--[a-z0-9-]+):\s*([^;]+);`)

func rootVars(t *testing.T, name string) map[string]string {
	t.Helper()

	data, err := assetsFS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	start := strings.Index(text, ":root {")
	if start < 0 {
		t.Fatalf("%s: missing :root block", name)
	}
	end := strings.Index(text[start:], "\n}")
	if end < 0 {
		t.Fatalf("%s: unclosed :root block", name)
	}

	vars := make(map[string]string)
	for _, match := range rootVarPattern.FindAllStringSubmatch(text[start:start+end], -1) {
		vars[match[1]] = strings.TrimSpace(match[2])
	}
	return vars
}

func TestScaffoldThemeVarsMatchBuiltIn(t *testing.T) {
	builtin := rootVars(t, "web/style.css")
	theme := rootVars(t, "scaffold/theme/theme.css")

	for name, want := range builtin {
		if got, ok := theme[name]; !ok {
			t.Errorf("scaffold theme missing %s", name)
		} else if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	for name := range theme {
		if _, ok := builtin[name]; !ok {
			t.Errorf("scaffold theme has extra %s", name)
		}
	}
}
