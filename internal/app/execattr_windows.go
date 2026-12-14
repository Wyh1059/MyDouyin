//go:build windows

package app

import (
	"os/exec"
	"syscall"
)

// hideExecWindow keeps git and go, console programs the GUI app starts, from
// opening console windows of their own.
func hideExecWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
