package store

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestScanDirsDedupPauseAndPersistence(t *testing.T) {
	base := t.TempDir()
	parent := filepath.Join(base, "Projects")
	child := filepath.Join(parent, "app")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(base, "settings.json")
	app := New()
	app.SetSettingsPath(settings)

	app.AddScanDir(child)
	app.AddScanDir(child)
	if got := app.ScanDirs(); len(got) != 1 {
		t.Fatalf("duplicate not removed: %v", got)
	}

	app.AddScanDir(parent)
	if got := app.ScanDirs(); len(got) != 1 || got[0] != parent {
		t.Fatalf("child not folded into parent: %v", got)
	}
	switch runtime.GOOS {
	case "windows":
		if got := ScanDirRisk(`C:\`); got != "driveRoot" {
			t.Errorf("C:\\ risk = %q", got)
		}
		if got := ScanDirRisk(`\\server\share`); got != "uncRoot" {
			t.Errorf("UNC risk = %q", got)
		}
	case "darwin":
		if got := ScanDirRisk("/Volumes/Macintosh HD"); got != "volumeRoot" {
			t.Errorf("/Volumes risk = %q", got)
		}
	}
	if got := ScanDirRisk("/"); got != "systemRoot" {
		t.Errorf("/ risk = %q", got)
	}

	app.SetScanDirEnabled(parent, false)
	if app.ScanDirEnabled(parent) {
		t.Fatal("paused root still enabled")
	}
	if got := app.EnabledScanDirs(); len(got) != 0 {
		t.Fatalf("paused root still scanned: %v", got)
	}

	again := New()
	again.SetSettingsPath(settings)
	again.LoadSettings()
	if again.ScanDirEnabled(parent) {
		t.Fatal("paused state did not persist")
	}
}
