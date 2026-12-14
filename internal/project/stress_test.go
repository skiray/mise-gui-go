package project

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// buildBigTree writes projects with configs plus filler files, so a scan meets
// the limits of the spec: thousands of entries, a handful of projects.
func buildBigTree(t *testing.T, projects, fillerPerProject int) string {
	t.Helper()
	root := t.TempDir()
	for p := 0; p < projects; p++ {
		dir := filepath.Join(root, fmt.Sprintf("group%02d", p%10), fmt.Sprintf("proj%03d", p))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "mise.toml"), []byte("[tools]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		for f := 0; f < fillerPerProject; f++ {
			name := filepath.Join(dir, fmt.Sprintf("file%02d.txt", f))
			if err := os.WriteFile(name, []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return root
}

// TestScanStressThousandsOfFiles is the spec's "scan 5000 files without
// freezing" item, in test form: the filesystem walk must stay well under a
// second and must report every project it found.
func TestScanStressThousandsOfFiles(t *testing.T) {
	const projects, filler = 200, 20 // ~4400 entries: under the 5000 cap
	created := time.Now()
	root := buildBigTree(t, projects, filler)
	t.Logf("built the tree in %s", time.Since(created).Round(time.Millisecond))

	start := time.Now()
	var last Progress
	found, err := Scan(context.Background(), []string{root}, DefaultLimits(), func(p Progress) {
		last = p
	})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	t.Logf("%d projects over %d files in %s (visited %d)", len(found), projects*(filler+1), elapsed.Round(time.Millisecond), last.Visited)
	if len(found) != projects {
		t.Fatalf("found %d projects, want %d", len(found), projects)
	}

	if elapsed > 500*time.Millisecond {
		t.Errorf("the walk took %s: too slow for the UI to stay responsive", elapsed)
	}
}

// TestScanCapsAConfigFreeTree checks the file limit on a tree that has no
// configs at all: the walk must stop rather than read the whole drive.
func TestScanCapsAConfigFreeTree(t *testing.T) {
	root := t.TempDir()
	for d := 0; d < 30; d++ {
		dir := filepath.Join(root, fmt.Sprintf("d%02d", d))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for f := 0; f < 40; f++ {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%02d.txt", f)), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	start := time.Now()
	found, err := Scan(context.Background(), []string{root}, Limits{MaxDepth: 6, MaxFiles: 100}, nil)
	elapsed := time.Since(start)
	// Stopping at the limit is not a silent truncation: the caller needs the
	// error to tell the user that the result may be incomplete.
	if !errors.Is(err, ErrLimitReached) {
		t.Fatalf("Scan err = %v, want ErrLimitReached", err)
	}
	if len(found) != 0 {
		t.Fatalf("a config-free tree returned %d projects", len(found))
	}
	t.Logf("stopped after the limit in %s", elapsed.Round(time.Millisecond))
}
