package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownParserSelection(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	writeFile(t, filepath.Join(root, "docs", "guide", "next.md"), "# Next\n\n~~gone~~\n")

	app := loadTestProject(t, root)
	page := mustPage(t, app, "guide/next.md")
	html, err := app.renderPageHTML(page, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(html), "<del>gone</del>") {
		t.Fatalf("default parser did not render GFM: %s", html)
	}

	writeFile(t, filepath.Join(root, "config", "docs.json"), `{"title": "Test docs", "clean_urls": true, "markdown_parser": "builtin"}`)
	app = loadTestProject(t, root)
	page = mustPage(t, app, "guide/next.md")
	html, err = app.renderPageHTML(page, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(html), "<del>") || !strings.Contains(string(html), "~~gone~~") {
		t.Fatalf("builtin parser did not render subset behaviour: %s", html)
	}
}

func TestInvalidMarkdownParser(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	writeFile(t, filepath.Join(root, "config", "docs.json"), `{"markdown_parser": "unknown"}`)

	if _, err := LoadApp(root, "config/docs.json", "", ""); err == nil || !strings.Contains(err.Error(), "markdown_parser") {
		t.Fatalf("expected markdown_parser validation error, got %v", err)
	}
}
