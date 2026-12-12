package mise

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLockfileSnapshotAndCleanup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MISE_CACHE_DIR", dir)
	lockDir := filepath.Join(dir, "lockfiles")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(lockDir, "old.lock")
	if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	before := SnapshotLockfiles()
	fresh := filepath.Join(lockDir, "fresh.lock")
	if err := os.WriteFile(fresh, []byte("fresh"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A file outside the lockfile directory must never be removed.
	outside := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	removed := CleanupLockfiles(before, "warning: "+fresh)
	if len(removed) != 1 || removed[0] != fresh {
		t.Fatalf("removed = %v, want %s", removed, fresh)
	}
	if _, err := os.Stat(old); err != nil {
		t.Errorf("old lock file was removed: %v", err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("outside file was removed: %v", err)
	}
}

func TestLockfileTouchedByCommandIsCleaned(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MISE_CACHE_DIR", dir)
	lockDir := filepath.Join(dir, "lockfiles")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(lockDir, "busy.lock")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := SnapshotLockfiles()
	time.Sleep(15 * time.Millisecond)
	if err := os.Chtimes(path, time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	removed := CleanupLockfiles(before, "")
	if len(removed) != 1 || removed[0] != path {
		t.Fatalf("removed = %v, want %s", removed, path)
	}
}
