//go:build !windows && !unix

package mise

import (
	"os"
	"os/exec"
)

// hideWindow does nothing away from Windows.
func hideWindow(cmd *exec.Cmd) {}

// killTree ends the process the command started.
func killTree(pid int) {
	if p, err := os.FindProcess(pid); err == nil {
		_ = p.Kill()
	}
}
