// Package sysinfo reads the machine's name, version, processor, memory and
// disk, for the dashboard's system card.
package sysinfo

// Info is what the dashboard shows about this computer.
type Info struct {
	// OSName is the product name, as "Windows 11 Pro".
	OSName string
	// OSVersion is the release, as "10.0.26100".
	OSVersion string
	// Build is the build number, as "26100".
	Build string
	// Arch is the processor architecture, as "amd64".
	Arch string
	// CPU is the processor's marketing name.
	CPU string
	// MemoryTotal and MemoryAvailable are bytes of RAM.
	MemoryTotal     int64
	MemoryAvailable int64
	// DiskTotal and DiskFree are bytes of the system drive.
	DiskTotal int64
	DiskFree  int64
}
