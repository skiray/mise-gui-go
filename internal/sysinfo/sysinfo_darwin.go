//go:build darwin

package sysinfo

import (
	"os"
	"runtime"

	"golang.org/x/sys/unix"
)

// Load reads the machine's facts with sysctl and statfs. No process is
// started: the system card should cost a few syscalls, not a shell.
func Load() Info {
	info := Info{Arch: runtime.GOARCH, OSName: "macOS"}

	if v, err := unix.Sysctl("kern.osproductversion"); err == nil {
		info.OSVersion = v
	}
	if b, err := unix.Sysctl("kern.osversion"); err == nil {
		info.Build = b
	}
	if cpu, err := unix.Sysctl("machdep.cpu.brand_string"); err == nil {
		info.CPU = cpu
	}
	if mem, err := unix.SysctlUint64("hw.memsize"); err == nil {
		info.MemoryTotal = int64(mem)
	}

	// macOS has no single "available memory" counter in sysctl. Free,
	// speculative and purgeable pages are the part the VM can hand out
	// without swapping; the count is an estimate, like `vm_stat` shows.
	if pageSize, err := unix.SysctlUint64("hw.pagesize"); err == nil && pageSize > 0 {
		var pages uint64
		for _, name := range []string{
			"vm.page_free_count",
			"vm.page_speculative_count",
			"vm.page_purgeable_count",
			"vm.page_inactive_count",
		} {
			if n, err := unix.SysctlUint32(name); err == nil {
				pages += uint64(n)
			}
		}
		if avail := int64(pages) * int64(pageSize); avail <= info.MemoryTotal {
			info.MemoryAvailable = avail
		} else {
			info.MemoryAvailable = info.MemoryTotal
		}
	}

	// On APFS "/" is the sealed system volume and "/System/Volumes/Data" is
	// where the user's files live. The data volume is the useful number for
	// "free disk"; fall back to "/" on older systems.
	root := "/"
	if _, err := os.Stat("/System/Volumes/Data"); err == nil {
		root = "/System/Volumes/Data"
	}
	var st unix.Statfs_t
	if err := unix.Statfs(root, &st); err == nil {
		bsize := uint64(st.Bsize)
		info.DiskTotal = int64(st.Blocks * bsize)
		info.DiskFree = int64(st.Bavail * bsize)
	}
	return info
}
