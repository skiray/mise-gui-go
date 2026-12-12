package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConfigAutoRefreshReloadsFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mise.toml")
	if err := os.WriteFile(path, []byte("[tools]\nnode = \"22\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := New()
	app.SetSettingsPath(filepath.Join(dir, "settings.json"))
	app.Page.Set(PageConfig)
	if err := app.OpenConfig(path); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if err := os.WriteFile(path, []byte("[tools]\nnode = \"24\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	app.AutoRefresh()
	if got := app.EditorText(); got != "[tools]\nnode = \"24\"\n" {
		t.Errorf("editor did not reload: %q", got)
	}
}
