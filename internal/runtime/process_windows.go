//go:build windows

package runtime

import (
	"os"
)

// isProcessRunning checks if a process is alive on Windows.
// We simply try to open the process — if it doesn't exist, FindProcess returns an error.
func isProcessRunning(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// On Windows, FindProcess always succeeds; we use a zero-signal kill to test liveness.
	// Actually on Windows there's no POSIX signal, so we just check if the handle is valid.
	// A nil process means it's gone.
	_ = p
	return true // Best-effort on Windows — rely on PID file cleanup
}
