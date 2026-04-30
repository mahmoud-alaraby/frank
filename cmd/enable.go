package cmd

import (
	"fmt"
	"os"

	"github.com/frankdev/frank/internal/config"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var enableCmd = &cobra.Command{
	Use:   "enable <feature>",
	Short: "Enable a Frank feature for the current project",
	Long: `Enables an optional feature in .frank.yaml.

Available features:
  realtime    Enable Mercure real-time hub for this project`,
	Args:    cobra.ExactArgs(1),
	Example: "  frank enable realtime",
	RunE:    runEnable,
}

func runEnable(cmd *cobra.Command, args []string) error {
	feature := args[0]

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	fmt.Println()
	ui.Print(ui.Header("Enabling " + feature))
	ui.Print(ui.Divider())
	fmt.Println()

	switch feature {
	case "realtime":
		return enableRealtime(cfg, cwd)
	default:
		return fmt.Errorf("unknown feature: %s\nAvailable: realtime", feature)
	}
}

func enableRealtime(cfg *config.Config, cwd string) error {
	if cfg.Realtime.Enabled {
		ui.Print(ui.Warn("Realtime (Mercure) is already enabled for this project."))
		return nil
	}

	cfg.Realtime.Enabled = true
	if cfg.Realtime.Provider == "" {
		cfg.Realtime.Provider = "mercure"
	}
	if cfg.Realtime.Port == 0 {
		cfg.Realtime.Port = 3000
	}

	if err := config.Save(cfg, cwd); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	ui.Print(ui.Success("Realtime support enabled!"))
	fmt.Println()
	ui.Print(ui.Label("Provider", "Mercure"))
	ui.Print(ui.Label("Hub port", fmt.Sprintf("%d", cfg.Realtime.Port)))
	fmt.Println()
	ui.Print(ui.Info("Run 'frank install mercure' to install the Mercure binary."))
	ui.Print(ui.Info("The hub will start automatically on next 'frank serve'."))
	fmt.Println()

	return nil
}
