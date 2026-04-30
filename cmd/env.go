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

// envCmd is the parent for all `frank env *` subcommands.
var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Manage project environments",
	Long:  `Create, list, and inspect environments defined in .frank.yaml.`,
}

// ── frank env list ────────────────────────────────────────────────────────────

var envListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all configured environments",
	RunE:    runEnvList,
}

// ── frank env create ──────────────────────────────────────────────────────────

var envCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new environment",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvCreate,
}

func init() {
	envCmd.AddCommand(envListCmd)
	envCmd.AddCommand(envCreateCmd)
}

func runEnvList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	cwd, _ := os.Getwd()
	mgr := env.New(cfg, cwd, store)
	infos := mgr.List()

	fmt.Println()
	ui.Print(ui.Header(fmt.Sprintf("Environments — %s", cfg.Name)))
	ui.Print(ui.Divider())
	fmt.Println()

	if len(infos) == 0 {
		ui.Print(ui.Warn("No environments defined. Run 'frank env create <name>'."))
		return nil
	}

	rows := [][]string{{"NAME", "ENV FILE", "DATABASE", "PORT", "STATUS", "ACTIVE"}}
	for _, info := range infos {
		active := ""
		if info.Active {
			active = "◆ default"
		}
		statusStr := ui.Status(info.Running)
		portStr := fmt.Sprintf("%d", info.Port)
		if info.Port == 0 {
			portStr = "—"
		}
		rows = append(rows, []string{
			ui.Env(info.Name),
			info.EnvFile,
			info.DB,
			portStr,
			statusStr,
			active,
		})
	}
	ui.Print(ui.Table(rows))
	fmt.Println()

	return nil
}

func runEnvCreate(cmd *cobra.Command, args []string) error {
	envName := args[0]

	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	cwd, _ := os.Getwd()
	mgr := env.New(cfg, cwd, store)

	err = ui.RunWithSpinner(fmt.Sprintf("Creating '%s' environment…", envName), func() error {
		return mgr.Create(envName)
	})
	if err != nil {
		return err
	}

	fmt.Println()
	ui.Print(ui.Success(fmt.Sprintf("Environment '%s' created", envName)))
	ui.Print(ui.Label("Env file", ".env."+envName))
	ui.Print(ui.Label("Database", cfg.Name+"_"+envName))
	fmt.Println()
	ui.Print(ui.Info(fmt.Sprintf("Start it with: frank serve --env=%s", envName)))
	fmt.Println()

	return nil
}
