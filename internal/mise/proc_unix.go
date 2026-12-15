//go:build unix

package mise

import (
	"os/exec"
	"syscall"
)

// hideWindow starts the command in its own process group. mise spawns helper
// processes for downloads and extraction; putting them in one group is what
// lets a cancel end the whole tree instead of only the parent.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killTree sends SIGKILL to the command's process group. A negative pid means
// "this group"; the group id is the pid of the process Run started.
func killTree(pid int) {
	if pid <= 0 {
		return
	}
	_ = syscall.Kill(-pid, syscall.SIGKILL)
}
