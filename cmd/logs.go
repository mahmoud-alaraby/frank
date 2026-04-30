package cmd

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/frankdev/frank/internal/config"
	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/internal/runtime"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var logsFollow bool

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "View or follow logs for an environment",
	Long: `View the log output of a running FrankenPHP environment.

Use -f or --follow to tail the log in real-time (Ctrl+C to stop).`,
	Example: `  frank logs
  frank logs --env=staging
  frank logs --follow`,
	RunE: runLogs,
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", false, "tail the log output")
}

func runLogs(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	frankDir, err := registry.FrankDir()
	if err != nil {
		return err
	}

	engine := runtime.NewEngine(frankDir, store)
	resolved := config.ResolveEnv(envFlag, "", cfg)
	envName := resolved.Name

	logPath := engine.LogFile(cfg.Name, envName)

	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		ui.Print(ui.Warn(fmt.Sprintf("No log file found for '%s'. Has the environment been started?", envName)))
		ui.Print(ui.Label("Expected path", logPath))
		return nil
	}

	fmt.Println()
	ui.Print(ui.Header(fmt.Sprintf("Logs — %s:%s", cfg.Name, ui.Env(envName))))
	ui.Print(ui.Divider())
	fmt.Println()

	if logsFollow {
		return tailLog(logPath)
	}

	// Print existing content
	data, err := os.ReadFile(logPath)
	if err != nil {
		return fmt.Errorf("reading log: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

// tailLog implements a simple log-tail loop.
func tailLog(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening log: %w", err)
	}
	defer f.Close()

	// Seek to end
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		return err
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	ui.Print(ui.Info("Following log output (Ctrl+C to stop)…"))
	fmt.Println()

	buf := make([]byte, 4096)
	for {
		select {
		case <-sigCh:
			fmt.Println()
			return nil
		default:
		}

		n, err := f.Read(buf)
		if n > 0 {
			fmt.Print(string(buf[:n]))
		}
		if err != nil && err != io.EOF {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
}
