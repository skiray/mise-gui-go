//go:build windows

package sysinfo

import (
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
)

// memoryStatusEx mirrors Windows's MEMORYSTATUSEX.
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// Load reads the machine's facts. Anything that cannot be read is left empty
// or zero: the card shows what it has.
func Load() Info {
	info := Info{Arch: runtime.GOARCH}

	if name, version, build := osName(); name != "" {
		// Windows 11 keeps reporting ProductName "Windows 10 Pro": the build
		// number is the only honest signal.
		if buildNum(build) >= 22000 && strings.HasPrefix(name, "Windows 10") {
			name = "Windows 11" + strings.TrimPrefix(name, "Windows 10")
		}
		info.OSName, info.OSVersion, info.Build = name, version, build
	}

	if k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE); err == nil {
		if s, _, err := k.GetStringValue("ProcessorNameString"); err == nil {
			info.CPU = strings.TrimSpace(s)
		}
		k.Close()
	}

	var mem memoryStatusEx
	mem.Length = uint32(unsafe.Sizeof(mem))
	if r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&mem))); r != 0 {
		info.MemoryTotal = int64(mem.TotalPhys)
		info.MemoryAvailable = int64(mem.AvailPhys)
	}

	drive, err := windows.UTF16PtrFromString(`C:\`)
	if err == nil {
		var free, total, freeToUser uint64
		if err := windows.GetDiskFreeSpaceEx(drive, &freeToUser, &total, &free); err == nil {
			info.DiskTotal = int64(total)
			info.DiskFree = int64(free)
		}
	}

	return info
}

// buildNum parses the build string for the Windows 11 check.
func buildNum(build string) int {
	n := 0
	for _, r := range build {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// osName reads the product name and the version from the registry.
func osName() (name, version, build string) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return "", "", ""
	}
	defer k.Close()

	name, _, _ = k.GetStringValue("ProductName")
	if name == "" {
		name = "Windows"
	}
	version, _, _ = k.GetStringValue("CurrentVersion")
	display, _, _ := k.GetStringValue("DisplayVersion")
	if display != "" {
		version = display
	}
	var buildNum uint32
	if v, _, err := k.GetIntegerValue("CurrentBuildNumber"); err == nil {
		buildNum = uint32(v)
	} else if v, _, err := k.GetStringValue("CurrentBuild"); err == nil {
		build = v
	}
	if buildNum != 0 {
		build = fmt.Sprint(buildNum)
	}
	return name, version, build
}
