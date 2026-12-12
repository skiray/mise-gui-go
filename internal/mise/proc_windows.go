//go:build windows

package mise

import (
	"os/exec"
	"strconv"
	"syscall"
)

// hideWindow keeps mise from opening a console window over the app.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// killTree ends a process and everything it started. mise spawns helpers for
// downloads and extraction, and killing only the parent leaves them running.
func killTree(pid int) {
	kill := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid))
	kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = kill.Run()
}
