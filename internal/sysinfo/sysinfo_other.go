//go:build !windows && !darwin

package sysinfo

import "runtime"

// Load reads what it can away from Windows: the architecture only.
func Load() Info { return Info{Arch: runtime.GOARCH} }
