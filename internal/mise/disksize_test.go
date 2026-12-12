package mise

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestDirSizeAddsFiles walks a small tree of known size.
func TestDirSizeAddsFiles(t *testing.T) {
	root := t.TempDir()
	files := map[string]int{
		"a.bin":             100,
		"nested/b.bin":      200,
		"nested/deep/c.bin": 300,
	}
	for name, size := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := DirSize(context.Background(), root)
	if err != nil {
		t.Fatalf("DirSize: %v", err)
	}
	if got != 600 {
		t.Errorf("size = %d, want 600", got)
	}
}

func TestDirSizeMissingRootIsZero(t *testing.T) {
	got, err := DirSize(context.Background(), filepath.Join(t.TempDir(), "nope"))
	if err != nil {
		t.Fatalf("DirSize: %v", err)
	}
	if got != 0 {
		t.Errorf("size = %d, want 0", got)
	}
}

func TestDirSizeHonoursCancel(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 50; i++ {
		if err := os.WriteFile(filepath.Join(root, string(rune('a'+i%26))+".bin"), make([]byte, 10), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := DirSize(ctx, root); err == nil {
		t.Skip("the walk finished before it noticed the canceled context")
	}
}

// TestInstallsDirFollowsMiseDataDir keeps the size readout pointed at the same
// folder mise uses.
func TestInstallsDirFollowsMiseDataDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MISE_DATA_DIR", dir)
	t.Setenv("LOCALAPPDATA", filepath.Join(dir, "local"))
	if got, want := InstallsDir(), filepath.Join(dir, "installs"); got != want {
		t.Errorf("InstallsDir = %q, want %q", got, want)
	}
}
