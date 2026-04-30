//go:build !windows

package runtime

import (
	"os/exec"
	"syscall"
)

// setSysProcAttr configures process isolation on Unix.
// Setpgid makes the child its own process group leader so we can kill the group.
func setSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
}
