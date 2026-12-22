package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func devGet(t *testing.T, dev *Dev, target string) *httptest.ResponseRecorder {
	t.Helper()

	recorder := httptest.NewRecorder()
	dev.handle(recorder, httptest.NewRequest(http.MethodGet, target, nil))

	return recorder
}

func TestDevReadsPageFromDiskEachTime(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	app := loadTestProject(t, root)
	dev := newDev(app, "config/docs.json", "", "")

	first := devGet(t, dev, "/guide/start/")
	if first.Code != http.StatusOK {
		t.Fatalf("initial status = %d", first.Code)
	}
	if !strings.Contains(first.Body.String(), "<h1 id=\"start\">Start") {
		t.Fatal("initial page did not render")
	}

	writeFile(t, filepath.Join(root, "docs", "guide", "start.md"), "# Changed\n\nNew body.\n")

	second := devGet(t, dev, "/guide/start/")
	if second.Code != http.StatusOK {
		t.Fatalf("second status = %d", second.Code)
	}
	if !strings.Contains(second.Body.String(), "<h1 id=\"changed\">Changed") {
		t.Fatal("dev did not read the edited source")
	}

	if dev.snapshot() != app {
		t.Fatal("editing a page must not replace the project snapshot")
	}
}

func TestDevSnapshotSwap(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	app := loadTestProject(t, root)
	dev := newDev(app, "config/docs.json", "", "")

	if dev.snapshot() != app {
		t.Fatal("snapshot changed without a config edit")
	}

	writeFile(t, filepath.Join(root, "config/docs.json"), `{
		"title": "Changed docs",
		"clean_urls": true
	}`)

	reloaded := dev.snapshot()
	if reloaded == app {
		t.Fatal("snapshot was not reloaded after a config edit")
	}
	if reloaded.Title != "Changed docs" {
		t.Fatalf("reloaded title = %q", reloaded.Title)
	}

	response := devGet(t, dev, "/guide/start/")
	if !strings.Contains(response.Body.String(), "<title>Start | Changed docs</title>") {
		t.Fatal("request did not use the swapped snapshot")
	}
}

func TestDevFailedReloadKeepsPreviousSnapshot(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	app := loadTestProject(t, root)
	dev := newDev(app, "config/docs.json", "", "")

	writeFile(t, filepath.Join(root, "config/docs.json"), `{"title": "Broken docs"`)

	if kept := dev.snapshot(); kept != app {
		t.Fatal("failed reload replaced the previous snapshot")
	}

	response := devGet(t, dev, "/guide/start/")
	if !strings.Contains(response.Body.String(), "<title>Start | Test docs</title>") {
		t.Fatal("request did not use the previous snapshot after a failed reload")
	}

	writeFile(t, filepath.Join(root, "config/docs.json"), `{
		"title": "Fixed docs",
		"clean_urls": true
	}`)

	fixed := dev.snapshot()
	if fixed == app {
		t.Fatal("snapshot did not reload after the config was fixed")
	}
	if fixed.Title != "Fixed docs" {
		t.Fatalf("reloaded title = %q", fixed.Title)
	}
}

func plainProject(t *testing.T) *App {
	t.Helper()

	root := t.TempDir()
	writeTestProject(t, root)
	writeFile(t, filepath.Join(root, "config", "docs.json"), `{"title": "Test docs", "clean_urls": false}`)

	return loadTestProject(t, root)
}

func TestDevRoutesMatchBuild(t *testing.T) {
	clean := newDev(loadTestProject(t, tempProject(t)), "config/docs.json", "", "")
	for target, want := range map[string]int{
		"/":                       http.StatusOK,
		"/guide":                  http.StatusOK,
		"/guide/":                 http.StatusOK,
		"/guide/index.html":       http.StatusOK,
		"/guide/start":            http.StatusOK,
		"/guide/start/":           http.StatusOK,
		"/guide/start/index.html": http.StatusOK,
		"/guide/start.html":       http.StatusNotFound,
		"/guide/start.md":         http.StatusNotFound,
	} {
		if got := devGet(t, clean, target).Code; got != want {
			t.Errorf("clean %s = %d, want %d", target, got, want)
		}
	}

	plain := newDev(plainProject(t), "config/docs.json", "", "")
	for target, want := range map[string]int{
		"/":                 http.StatusOK,
		"/guide":            http.StatusOK,
		"/guide/":           http.StatusOK,
		"/guide/start.html": http.StatusOK,
		"/guide/index.html": http.StatusOK,
		"/guide/start/":     http.StatusOK,
		"/guide/start":      http.StatusOK,
		"/guide/start.md":   http.StatusNotFound,
	} {
		if got := devGet(t, plain, target).Code; got != want {
			t.Errorf("plain %s = %d, want %d", target, got, want)
		}
	}
}

func tempProject(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	writeTestProject(t, root)

	return root
}

func TestDevCustomThemeCSS(t *testing.T) {
	root := t.TempDir()
	writeTestProject(t, root)
	writeFile(t, filepath.Join(root, "config", "docs.json"), `{"title": "Test docs", "clean_urls": true, "theme_css": "theme.css"}`)
	writeFile(t, filepath.Join(root, "theme.css"), ":root { --bg: #123456; }\n")
	app := loadTestProject(t, root)
	dev := newDev(app, "config/docs.json", "", "")

	response := devGet(t, dev, "/assets/theme.css")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "#123456") {
		t.Fatalf("custom theme response = %d %q", response.Code, response.Body.String())
	}
	if page := devGet(t, dev, "/").Body.String(); !strings.Contains(page, `href="/assets/theme.css?v=`) {
		t.Fatalf("page does not link the custom theme: %q", page)
	}

	writeFile(t, filepath.Join(root, "theme.css"), ":root { --bg: #654321; --accent: #abcdef; }\n")
	reloaded := dev.snapshot()
	if reloaded == app || reloaded.AssetVersion == app.AssetVersion {
		t.Fatal("dev did not reload the custom theme")
	}
	if response := devGet(t, dev, "/assets/theme.css"); !strings.Contains(response.Body.String(), "#654321") {
		t.Fatalf("dev served stale theme: %q", response.Body.String())
	}
	if page := devGet(t, dev, "/").Body.String(); !strings.Contains(page, "/assets/theme.css?v="+reloaded.AssetVersion) {
		t.Fatalf("page did not use the updated theme version: %q", page)
	}
}
