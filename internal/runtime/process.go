package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	pidDir = "pids"
)

// PIDFile returns the path to the PID file for a project+environment.
//
//	~/.frank/pids/<project>-<env>.pid
func PIDFile(frankDir, project, env string) string {
	safe := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
				return '-'
			}
			return r
		}, s)
	}
	return filepath.Join(frankDir, pidDir, safe(project)+"-"+safe(env)+".pid")
}

// WritePID writes a process ID to the PID file.
func WritePID(frankDir, project, env string, pid int) error {
	dir := filepath.Join(frankDir, pidDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(PIDFile(frankDir, project, env), []byte(strconv.Itoa(pid)), 0644)
}

// ReadPID reads the PID from a PID file.
// Returns 0 and no error if the file doesn't exist.
func ReadPID(frankDir, project, env string) (int, error) {
	data, err := os.ReadFile(PIDFile(frankDir, project, env))
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("invalid PID in file: %w", err)
	}
	return pid, nil
}

// RemovePID deletes the PID file for a project+environment.
func RemovePID(frankDir, project, env string) error {
	path := PIDFile(frankDir, project, env)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// IsRunning returns true if the process with the given PID exists and is alive.
func IsRunning(pid int) bool {
	if pid <= 0 {
		return false
	}
	return isProcessRunning(pid)
}
