//go:build windows

package mise

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunUsesClientDir checks the fix for "started inside a project": unless
// the caller names a directory, mise must run in the neutral client directory
// rather than inheriting the app's launch directory.
func TestRunUsesClientDir(t *testing.T) {
	dir := t.TempDir()
	c := &Client{Path: "cmd.exe", Dir: dir}
	res, err := c.Run(context.Background(), RunOptions{}, "/c", "cd")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := strings.TrimSpace(res.StdoutText())
	if !strings.EqualFold(filepath.Clean(got), filepath.Clean(dir)) {
		t.Fatalf("cd printed %q, want %q", got, dir)
	}
}

func TestDefaultDirIsHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home directory on this machine")
	}
	if got := DefaultDir(); !strings.EqualFold(filepath.Clean(got), filepath.Clean(home)) {
		t.Fatalf("DefaultDir = %q, want home %q", got, home)
	}
}
