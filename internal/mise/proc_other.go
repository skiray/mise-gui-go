//go:build !windows && !unix

package mise

import (
	"os"
	"os/exec"
)

// hideWindow has nothing to do here: this platform has neither a window to
// hide (Windows) nor a process group to set (Unix).
func hideWindow(cmd *exec.Cmd) {}

// killTree ends the process the command started.
func killTree(pid int) {
	if p, err := os.FindProcess(pid); err == nil {
		_ = p.Kill()
	}
}
