//go:build darwin

package sysinfo

import "testing"

// TestLoadReadsMacFacts checks the card gets real numbers on a Mac: the
// version and build come from sysctl, and memory and disk are positive.
func TestLoadReadsMacFacts(t *testing.T) {
	info := Load()
	if info.Arch == "" {
		t.Error("Arch is empty")
	}
	if info.OSName != "macOS" {
		t.Errorf("OSName = %q, want macOS", info.OSName)
	}
	if info.OSVersion == "" || info.Build == "" {
		t.Errorf("version/build missing: %+v", info)
	}
	if info.CPU == "" {
		t.Error("CPU is empty")
	}
	if info.MemoryTotal <= 0 {
		t.Errorf("MemoryTotal = %d", info.MemoryTotal)
	}
	if info.MemoryAvailable < 0 || info.MemoryAvailable > info.MemoryTotal {
		t.Errorf("MemoryAvailable = %d, total = %d", info.MemoryAvailable, info.MemoryTotal)
	}
	if info.DiskTotal <= 0 || info.DiskFree < 0 || info.DiskFree > info.DiskTotal {
		t.Errorf("disk = %d total / %d free", info.DiskTotal, info.DiskFree)
	}
}
