package runtime

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/frankdev/frank/internal/config"
	"github.com/frankdev/frank/internal/env"
	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/pkg/portalloc"
)

// Engine manages FrankenPHP processes.
type Engine struct {
	frankDir string
	store    *registry.Store
}

// NewEngine creates a new Engine.
func NewEngine(frankDir string, store *registry.Store) *Engine {
	return &Engine{frankDir: frankDir, store: store}
}

// StartOptions carries everything needed to start one FrankenPHP instance.
type StartOptions struct {
	Project     *config.Config
	EnvName     string
	ProjectRoot string
	BinPath     string // path to frankenphp binary; auto-detected if empty
}

// Start launches a FrankenPHP instance for the given environment.
// It generates a Caddyfile, allocates ports, spawns the process, and records the PID.
func (e *Engine) Start(ctx context.Context, opts StartOptions) (*registry.Instance, error) {
	cfg := opts.Project
	envCfg, ok := cfg.Environments[opts.EnvName]
	if !ok {
		return nil, fmt.Errorf("environment '%s' not found in .frank.yaml", opts.EnvName)
	}

	// ── Port allocation ───────────────────────────────────────────────────
	port := envCfg.Port
	if port == 0 {
		var err error
		port, err = portalloc.Next(8000)
		if err != nil {
			return nil, fmt.Errorf("allocating port: %w", err)
		}
		envCfg.Port = port
	}

	adminPort := envCfg.AdminPort
	if adminPort == 0 {
		var err error
		adminPort, err = portalloc.Next(port + 100)
		if err != nil {
			return nil, fmt.Errorf("allocating admin port: %w", err)
		}
		envCfg.AdminPort = adminPort
	}

	// ── .env loading ──────────────────────────────────────────────────────
	envFilePath := filepath.Join(opts.ProjectRoot, envCfg.EnvFile)
	dotenv, err := env.LoadDotEnv(envFilePath)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", envCfg.EnvFile, err)
	}

	// ── Generate Caddyfile ────────────────────────────────────────────────
	caddyOpts := CaddyfileOptions{
		ProjectName:  cfg.Name,
		EnvName:      opts.EnvName,
		ProjectRoot:  opts.ProjectRoot,
		Port:         port,
		AdminPort:    adminPort,
		WorkerScript: envCfg.WorkerScript,
		WorkerCount:  envCfg.WorkerCount,
		Debug:        envCfg.Debug,
		EnvFile:      envFilePath,
	}

	caddyContent, err := GenerateCaddyfile(caddyOpts)
	if err != nil {
		return nil, fmt.Errorf("generating Caddyfile: %w", err)
	}

	caddyfilePath := filepath.Join(e.frankDir, "caddyfiles", cfg.Name+"-"+opts.EnvName+".Caddyfile")
	if err := os.MkdirAll(filepath.Dir(caddyfilePath), 0755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(caddyfilePath, []byte(caddyContent), 0644); err != nil {
		return nil, fmt.Errorf("writing Caddyfile: %w", err)
	}

	// ── Resolve binary ────────────────────────────────────────────────────
	binPath := opts.BinPath
	if binPath == "" {
		binPath = e.resolveBinary()
	}
	if binPath == "" {
		return nil, fmt.Errorf("frankenphp binary not found — run 'frank install frankenphp' first")
	}

	// ── Build environment for child process ───────────────────────────────
	childEnv := append(os.Environ(), dotenv.Environ()...)
	childEnv = append(childEnv,
		"FRANK_ENV="+opts.EnvName,
		"FRANK_PROJECT="+cfg.Name,
		fmt.Sprintf("SERVER_PORT=%d", port),
	)

	// ── Log file ──────────────────────────────────────────────────────────
	logDir := filepath.Join(e.frankDir, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, err
	}
	logFile := filepath.Join(logDir, cfg.Name+"-"+opts.EnvName+".log")
	lf, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("opening log file: %w", err)
	}

	// ── Spawn FrankenPHP ──────────────────────────────────────────────────
	cmd := exec.CommandContext(ctx, binPath, "run", "--config", caddyfilePath)
	cmd.Env = childEnv
	cmd.Dir = opts.ProjectRoot
	cmd.Stdout = lf
	cmd.Stderr = lf

	// Make the process a session leader so we can kill the group later.
	setSysProcAttr(cmd)

	if err := cmd.Start(); err != nil {
		_ = lf.Close()
		return nil, fmt.Errorf("starting FrankenPHP: %w", err)
	}

	// ── Record PID ────────────────────────────────────────────────────────
	pid := cmd.Process.Pid
	if err := WritePID(e.frankDir, cfg.Name, opts.EnvName, pid); err != nil {
		_ = cmd.Process.Kill()
		return nil, fmt.Errorf("writing PID: %w", err)
	}

	inst := &registry.Instance{
		Env:       opts.EnvName,
		PID:       pid,
		Port:      port,
		AdminPort: adminPort,
		Status:    "running",
		StartedAt: time.Now(),
	}
	e.store.SetInstance(cfg.Name, opts.EnvName, inst)
	_ = e.store.Save()

	// Detach — let the child process live independently.
	go func() {
		_ = cmd.Wait()
		inst.Status = "stopped"
		inst.StoppedAt = time.Now()
		_ = RemovePID(e.frankDir, cfg.Name, opts.EnvName)
		_ = e.store.Save()
		_ = lf.Close()
	}()

	return inst, nil
}

// Stop sends a termination signal to the FrankenPHP process for an environment.
func (e *Engine) Stop(projectName, envName string) error {
	pid, err := ReadPID(e.frankDir, projectName, envName)
	if err != nil {
		return err
	}
	if pid == 0 {
		return fmt.Errorf("no running instance found for %s:%s", projectName, envName)
	}
	return killProcess(pid)
}

// Reload sends an admin API reload request to a running FrankenPHP instance.
func (e *Engine) Reload(projectName, envName string, adminPort int) error {
	url := fmt.Sprintf("http://localhost:%d/load", adminPort)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("reload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("reload returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// IsRunningEnv returns true if a FrankenPHP instance is currently live.
func (e *Engine) IsRunningEnv(projectName, envName string) bool {
	pid, err := ReadPID(e.frankDir, projectName, envName)
	if err != nil || pid == 0 {
		return false
	}
	return IsRunning(pid)
}

// LogFile returns the path to the log file for a project+env.
func (e *Engine) LogFile(projectName, envName string) string {
	return filepath.Join(e.frankDir, "logs", projectName+"-"+envName+".log")
}

// ── Internal helpers ──────────────────────────────────────────────────────────

func (e *Engine) resolveBinary() string {
	// 1. ~/.frank/bin/frankenphp(.exe)
	name := "frankenphp"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	local := filepath.Join(e.frankDir, "bin", name)
	if _, err := os.Stat(local); err == nil {
		return local
	}

	// 2. PATH
	if path, err := exec.LookPath(name); err == nil {
		return path
	}

	// 3. Check for frankenphp in common locations
	candidates := []string{
		`C:\frank\bin\frankenphp.exe`,
		`C:\Program Files\frankenphp\frankenphp.exe`,
	}
	if runtime.GOOS != "windows" {
		candidates = []string{
			"/usr/local/bin/frankenphp",
			"/opt/homebrew/bin/frankenphp",
		}
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}

	return ""
}

// killProcess terminates a process by PID (cross-platform).
func killProcess(pid int) error {
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

// BinDir returns the ~/.frank/bin directory path.
func BinDir(frankDir string) string {
	return filepath.Join(frankDir, "bin")
}

// CaddyfileDir returns the directory where generated Caddyfiles are stored.
func CaddyfileDir(frankDir string) string {
	return filepath.Join(frankDir, "caddyfiles")
}

// LogDir returns the FrankenPHP log directory.
func LogDir(frankDir string) string {
	return filepath.Join(frankDir, "logs")
}

// sanitizeEnvName returns a safe string usable in file names.
func sanitizeEnvName(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' {
			return '-'
		}
		return r
	}, s)
}
