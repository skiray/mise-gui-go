//go:build !windows

package mise

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLocateFindsInstallerDefault checks the path the official install script
// uses is found even when PATH is empty, as it is for an app opened from
// Finder.
func TestLocateFindsInstallerDefault(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(bin, "mise")
	if err := os.WriteFile(want, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", t.TempDir()) // nothing named mise on PATH

	got, err := Locate()
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	if got != want {
		t.Errorf("Locate = %q, want %q", got, want)
	}
}

// TestLocateCandidatesOrder pins the priority: the installer's ~/.local/bin
// first, then Homebrew's two prefixes.
func TestLocateCandidatesOrder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	got := locateCandidates()
	want := []string{
		filepath.Join(home, ".local", "bin", "mise"),
		"/opt/homebrew/bin/mise",
		"/usr/local/bin/mise",
	}
	if len(got) != len(want) {
		t.Fatalf("locateCandidates = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("candidate %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestUnixInstallHints(t *testing.T) {
	if InstallCommand() == "" {
		t.Error("InstallCommand is empty")
	}
	if ExamplePath() == "" {
		t.Error("ExamplePath is empty")
	}
}
