//go:build windows

package mise

import "testing"

// TestLocateCandidatesWindows keeps the Windows install locations intact.
func TestLocateCandidatesWindows(t *testing.T) {
	t.Setenv("LOCALAPPDATA", `C:\Users\you\AppData\Local`)
	t.Setenv("USERPROFILE", `C:\Users\you`)
	got := locateCandidates()
	want := []string{
		`C:\Users\you\AppData\Local\Microsoft\WinGet\Links\mise.exe`,
		`C:\Users\you\.local\bin\mise.exe`,
		`C:\Users\you\AppData\Local\Programs\mise\mise.exe`,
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

func TestWindowsInstallHints(t *testing.T) {
	if InstallCommand() == "" {
		t.Error("InstallCommand is empty")
	}
	if ExamplePath() == "" {
		t.Error("ExamplePath is empty")
	}
}
