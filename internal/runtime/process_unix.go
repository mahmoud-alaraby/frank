//go:build !windows

package runtime

import (
	"os"
	"syscall"
)

// isProcessRunning checks if a process is alive on Unix by sending signal 0.
func isProcessRunning(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = p.Signal(syscall.Signal(0))
	return err == nil
}
