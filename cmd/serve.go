package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/frankdev/frank/internal/config"
	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/internal/runtime"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var serveAll bool

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start FrankenPHP for the resolved environment",
	Long: `Starts a FrankenPHP process for the target environment.

Environment resolution order:
  1. --env flag
  2. default_env in .frank.yaml
  3. TLD hint (advisory only)
  4. fallback: local

Use --all to start all configured environments concurrently.`,
	Example: `  frank serve
  frank serve --env=staging
  frank serve --env=production
  frank serve --all`,
	RunE: runServe,
}

func init() {
	serveCmd.Flags().BoolVar(&serveAll, "all", false, "start all configured environments")
}

func runServe(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	// ── Load config ───────────────────────────────────────────────────────
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	// ── Open registry ─────────────────────────────────────────────────────
	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	frankDir, err := registry.FrankDir()
	if err != nil {
		return err
	}

	engine := runtime.NewEngine(frankDir, store)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println()
		ui.Print(ui.Warn("Shutting down… (Ctrl+C again to force)"))
		cancel()
	}()

	// ── Resolve environments to start ─────────────────────────────────────
	var envNames []string
	if serveAll {
		for name := range cfg.Environments {
			envNames = append(envNames, name)
		}
	} else {
		resolved := config.ResolveEnv(envFlag, "", cfg)
		envNames = []string{resolved.Name}
		ui.Print(ui.Info(fmt.Sprintf("Environment resolved via %s", resolved.Source)))
	}

	// ── Start each environment ────────────────────────────────────────────
	fmt.Println()
	ui.Print(ui.Header(fmt.Sprintf("Starting %s", cfg.Name)))
	ui.Print(ui.Divider())
	fmt.Println()

	var instances []*registry.Instance
	for _, envName := range envNames {
		if _, ok := cfg.Environments[envName]; !ok {
			ui.Print(ui.Error(fmt.Sprintf("Environment '%s' not defined in .frank.yaml", envName)))
			continue
		}

		err := ui.RunWithSpinner(
			fmt.Sprintf("Starting %s environment…", ui.Env(envName)),
			func() error {
				inst, err := engine.Start(ctx, runtime.StartOptions{
					Project:     cfg,
					EnvName:     envName,
					ProjectRoot: cwd,
				})
				if err != nil {
					return err
				}
				instances = append(instances, inst)
				return nil
			},
		)
		if err != nil {
			ui.Print(ui.Error(fmt.Sprintf("Failed to start %s: %v", envName, err)))
		}
	}

	if len(instances) == 0 {
		return fmt.Errorf("no environments started")
	}

	// ── Print running summary ─────────────────────────────────────────────
	fmt.Println()
	ui.Print(ui.Success(fmt.Sprintf("%d environment(s) running", len(instances))))
	fmt.Println()

	rows := [][]string{{"ENVIRONMENT", "URL", "PORT", "PID"}}
	for _, inst := range instances {
		rows = append(rows, []string{
			inst.Env,
			fmt.Sprintf("http://localhost:%d", inst.Port),
			fmt.Sprintf("%d", inst.Port),
			fmt.Sprintf("%d", inst.PID),
		})
	}
	ui.Print(ui.Table(rows))
	fmt.Println()
	ui.Print(ui.Divider())
	ui.Print(ui.Info("Press Ctrl+C to stop"))
	fmt.Println()

	// ── Wait for context cancellation ─────────────────────────────────────
	<-ctx.Done()

	// Stop all instances
	for _, inst := range instances {
		_ = engine.Stop(cfg.Name, inst.Env)
	}

	return nil
}
