package sysinfo

import "testing"

// TestLoadReadsThisMachine prints what was read, and checks the parts that must
// be there on any Windows machine running the app.
func TestLoadReadsThisMachine(t *testing.T) {
	info := Load()
	t.Logf("%s %s build %s (%s) · %s", info.OSName, info.OSVersion, info.Build, info.Arch, info.CPU)
	t.Logf("memory %.1f/%.1f GB · disk %.0f/%.0f GB",
		float64(info.MemoryAvailable)/(1<<30), float64(info.MemoryTotal)/(1<<30),
		float64(info.DiskFree)/(1<<30), float64(info.DiskTotal)/(1<<30))

	if info.OSName == "" {
		t.Error("no OS name")
	}
	if info.Arch == "" {
		t.Error("no architecture")
	}
	if info.MemoryTotal <= 0 {
		t.Error("no total memory")
	}
	if info.DiskTotal <= 0 {
		t.Error("no disk total")
	}
}
