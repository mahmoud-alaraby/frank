package cmd

import (
	"fmt"

	"github.com/frankdev/frank/internal/config"
	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/internal/runtime"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show running environments and their ports",
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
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

	fmt.Println()
	ui.Print(ui.Header(fmt.Sprintf("Status — %s", cfg.Name)))
	ui.Print(ui.Divider())
	fmt.Println()

	rows := [][]string{{"ENVIRONMENT", "PORT", "PID", "STATUS", "LOG"}}

	project, hasProject := store.Projects[cfg.Name]

	for envName, envCfg := range cfg.Environments {
		isRunning := engine.IsRunningEnv(cfg.Name, envName)
		pid := 0
		port := envCfg.Port
		logPath := engine.LogFile(cfg.Name, envName)

		if hasProject {
			if inst, ok := project.Instances[envName]; ok {
				pid = inst.PID
				if inst.Port > 0 {
					port = inst.Port
				}
			}
		}

		portStr := fmt.Sprintf("%d", port)
		if port == 0 {
			portStr = "—"
		}
		pidStr := fmt.Sprintf("%d", pid)
		if pid == 0 {
			pidStr = "—"
		}

		rows = append(rows, []string{
			ui.Env(envName),
			portStr,
			pidStr,
			ui.Status(isRunning),
			logPath,
		})
	}

	ui.Print(ui.Table(rows))
	fmt.Println()

	return nil
}
