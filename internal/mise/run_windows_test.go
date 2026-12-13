//go:build windows

package mise

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

// TestRunReportsTruncatedOutput pins what happens to a line past the reader's
// limit: the run must end normally and say the output was cut, not lose the
// rest of the stream silently.
func TestRunReportsTruncatedOutput(t *testing.T) {
	c := &Client{Path: "powershell", Dir: t.TempDir()}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.Run(ctx, RunOptions{Timeout: 10 * time.Second},
		"-NoProfile", "-NonInteractive", "-Command",
		"[Console]::Out.WriteLine('x' * 5000000); [Console]::Out.WriteLine('tail-line')")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	lines := res.Stdout
	if len(lines) == 0 || !strings.Contains(strings.Join(lines, "\n"), "truncated") {
		t.Errorf("a too-long line did not report truncation: %d lines: %v", len(lines), lines)
	}
	if len(lines) < 2 || lines[len(lines)-1] != "tail-line" {
		t.Errorf("output after the long line was lost: %v", lines)
	}
}
