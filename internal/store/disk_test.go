package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestHumanBytes covers the size labels the dashboard shows.
func TestHumanBytes(t *testing.T) {
	cases := map[int64]string{
		0:                      "0 B",
		512:                    "512 B",
		1024:                   "1.0 KB",
		1536:                   "1.5 KB",
		1024 * 1024:            "1.0 MB",
		3 * 1024 * 1024 * 1024: "3.0 GB",
	}
	for in, want := range cases {
		if got := HumanBytes(in); got != want {
			t.Errorf("HumanBytes(%d) = %q, want %q", in, got, want)
		}
	}
}

// TestLoadDiskUsageMeasuresTheInstallsDir points MISE_DATA_DIR at a temp folder
// and checks the dashboard's number matches what is in it.
func TestLoadDiskUsageMeasuresTheInstallsDir(t *testing.T) {
	dataDir := t.TempDir()
	installs := filepath.Join(dataDir, "installs", "node", "22.24.0")
	if err := os.MkdirAll(installs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(installs, "node.exe"), make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MISE_DATA_DIR", dataDir)

	app := New()
	tt := ui.NewTester(func() {
		ui.Button("measure").OnClick(func() { app.LoadDiskUsage() })
	}, 400, 300)
	if err := tt.Click("measure"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, func() bool { return !app.DiskBusy.Peek() && app.DiskUsage.Peek() > 0 })

	if got := app.DiskUsage.Peek(); got != 4096 {
		t.Errorf("usage = %d, want 4096", got)
	}
}

// TestLoadDiskUsageThrottles keeps a redraw from walking the folder again.
func TestLoadDiskUsageThrottles(t *testing.T) {
	t.Setenv("MISE_DATA_DIR", t.TempDir())
	app := New()
	app.mu.Lock()
	app.diskLoadedAt = time.Now()
	app.mu.Unlock()

	tt := ui.NewTester(func() {
		ui.Button("measure").OnClick(func() { app.LoadDiskUsage() })
	}, 400, 300)
	if err := tt.Click("measure"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.DiskBusy.Peek() {
		t.Error("a recent measurement was started again")
	}
}
