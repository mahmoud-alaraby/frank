//go:build windows

package runtime

import (
	"os/exec"
	"syscall"
)

// setSysProcAttr configures process isolation on Windows.
// On Windows, CREATE_NEW_PROCESS_GROUP lets us send Ctrl+Break to the whole group.
func setSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP,
	}
}
