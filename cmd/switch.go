package cmd

import (
	"fmt"
	"os"

	"github.com/frankdev/frank/internal/config"
	"github.com/frankdev/frank/internal/env"
	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var switchCmd = &cobra.Command{
	Use:   "switch <environment>",
	Short: "Switch the default active environment",
	Long: `Updates default_env in .frank.yaml and the Frank registry.

The switched environment will be used by 'frank serve' when no --env flag is given.`,
	Args:    cobra.ExactArgs(1),
	Example: "  frank switch staging",
	RunE:    runSwitch,
}

func runSwitch(cmd *cobra.Command, args []string) error {
	targetEnv := args[0]

	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	if _, ok := cfg.Environments[targetEnv]; !ok {
		ui.Print(ui.Error(fmt.Sprintf("Environment '%s' not defined in .frank.yaml", targetEnv)))
		ui.Print(ui.Info("Available: " + envNames(cfg)))
		return fmt.Errorf("unknown environment: %s", targetEnv)
	}

	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	cwd, _ := os.Getwd()
	mgr := env.New(cfg, cwd, store)

	previous := cfg.DefaultEnv
	if err := mgr.Switch(targetEnv); err != nil {
		return err
	}

	fmt.Println()
	ui.Print(ui.Success(fmt.Sprintf("Switched to '%s'", targetEnv)))
	ui.Print(ui.Label("From", previous))
	ui.Print(ui.Label("To", targetEnv))
	fmt.Println()
	ui.Print(ui.Info("Run 'frank serve' to start the new default environment."))
	fmt.Println()

	return nil
}

func envNames(cfg *config.Config) string {
	names := ""
	for name := range cfg.Environments {
		if names != "" {
			names += ", "
		}
		names += name
	}
	return names
}
