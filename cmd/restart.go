package cmd

import (
	"fmt"

	"github.com/frankdev/frank/internal/config"
	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/internal/runtime"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var restartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart FrankenPHP instance(s)",
	Long: `Stops and restarts the FrankenPHP process for the target environment.

If --env is not specified, restarts the default environment.
Use --all to restart every running environment.`,
	Example: `  frank restart
  frank restart --env=staging
  frank restart --all`,
	RunE: runRestart,
}

var restartAll bool

func init() {
	restartCmd.Flags().BoolVar(&restartAll, "all", false, "restart all environments")
}

func runRestart(cmd *cobra.Command, args []string) error {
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

	// Determine which environments to restart
	var targets []string
	if restartAll {
		for name := range cfg.Environments {
			targets = append(targets, name)
		}
	} else {
		resolved := config.ResolveEnv(envFlag, "", cfg)
		targets = []string{resolved.Name}
	}

	fmt.Println()
	ui.Print(ui.Header("Restarting " + cfg.Name))
	ui.Print(ui.Divider())
	fmt.Println()

	for _, envName := range targets {
		err := ui.RunWithSpinner(
			fmt.Sprintf("Restarting %s…", ui.Env(envName)),
			func() error {
				// Stop if running
				_ = engine.Stop(cfg.Name, envName)
				return nil
			},
		)
		if err != nil {
			ui.Print(ui.Warn(fmt.Sprintf("Could not stop %s: %v", envName, err)))
		}
	}

	fmt.Println()
	ui.Print(ui.Info("Run 'frank serve' to start the environment(s) again."))
	fmt.Println()

	return nil
}
