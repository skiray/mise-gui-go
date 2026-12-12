package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"mise-gui-go/internal/mise"
)

// fakeMise writes a file that stands in for mise.exe.
func fakeMise(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "mise.exe")
	if err := os.WriteFile(path, []byte("not a real executable"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestSetMisePathPinsAndReloads checks the manual path: it is saved, the cached
// client is dropped, and the next read uses the pinned file.
func TestSetMisePathPinsAndReloads(t *testing.T) {
	dir := t.TempDir()
	path := fakeMise(t, dir)
	settingsPath := filepath.Join(dir, "settings.json")

	app := New()
	app.SetSettingsPath(settingsPath)
	app.SetRunner(&fakeRunner{}) // stand-in until the path is pinned

	tt := ui.NewTester(func() {
		ui.Button("pin").OnClick(func() { _ = app.SetMisePath(path) })
		ui.Button("clear").OnClick(func() { _ = app.ClearMisePath() })
	}, 400, 300)

	if err := tt.Click("pin"); err != nil {
		t.Fatal(err)
	}
	if got := app.MisePathSetting(); got != path {
		t.Fatalf("pinned path = %q, want %q", got, path)
	}
	if got := app.MisePathInput.Peek(); got != path {
		t.Errorf("input = %q, want the pinned path", got)
	}

	// The cache is dropped and the next run() uses the pinned file.
	app.mu.Lock()
	app.runner = nil
	app.mu.Unlock()
	runner, err := app.run()
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	c, ok := runner.(*mise.Client)
	if !ok || c.Path != path {
		t.Fatalf("runner = %#v, want a client on %q", runner, path)
	}

	// The setting survives a restart.
	again := New()
	again.SetSettingsPath(settingsPath)
	again.LoadSettings()
	if got := again.MisePathSetting(); got != path {
		t.Errorf("after reload = %q, want %q", got, path)
	}

	if err := tt.Click("clear"); err != nil {
		t.Fatal(err)
	}
	if got := app.MisePathSetting(); got != "" {
		t.Errorf("after clearing = %q, want auto", got)
	}
}

// TestSetMisePathRefusesMissingFiles keeps a typo from breaking the app: the
// old setting stays and the user is told.
func TestSetMisePathRefusesMissingFiles(t *testing.T) {
	dir := t.TempDir()
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	app.SetRunner(&fakeRunner{})

	missing := filepath.Join(dir, "nope.exe")
	tt := ui.NewTester(func() {
		ui.Button("pin").OnClick(func() { _ = app.SetMisePath(missing) })
	}, 400, 300)
	if err := tt.Click("pin"); err != nil {
		t.Fatal(err)
	}
	if got := app.MisePathSetting(); got != "" {
		t.Errorf("a missing file was pinned: %q", got)
	}
	if got := app.Notice.Peek(); got == "" {
		t.Error("the user was not told the path is wrong")
	}
}

// TestClearMisePathSaysAuto checks the notice when the override is dropped.
func TestClearMisePathSaysAuto(t *testing.T) {
	dir := t.TempDir()
	path := fakeMise(t, dir)
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))

	tt := ui.NewTester(func() {
		ui.Button("pin").OnClick(func() { _ = app.SetMisePath(path) })
		ui.Button("clear").OnClick(func() { _ = app.ClearMisePath() })
	}, 400, 300)

	if err := tt.Click("pin"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("clear"); err != nil {
		t.Fatal(err)
	}
	want := app.T("settings.misePathAutoSet")
	if got := app.Notice.Peek(); got != want {
		t.Errorf("notice = %q, want %q", got, want)
	}
}
