package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var parkCmd = &cobra.Command{
	Use:   "park",
	Short: "Register current directory as a parked path",
	Long: `Registers the current directory so that all subdirectories
are automatically recognized as Frank-managed projects.

Similar to Laravel Valet's 'park' command.`,
	RunE: runPark,
}

var linkCmd = &cobra.Command{
	Use:   "link [name]",
	Short: "Link the current directory as a named Frank project",
	Long: `Registers the current directory as a named Frank project in the global registry.

If no name is given, the directory name is used.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runLink,
}

func runPark(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	store.AddParkedPath(cwd)
	if err := store.Save(); err != nil {
		return err
	}

	fmt.Println()
	ui.Print(ui.Success(fmt.Sprintf("Parked: %s", cwd)))
	ui.Print(ui.Info("All subdirectories will be auto-discovered by Frank."))
	fmt.Println()

	return nil
}

func runLink(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	name := filepath.Base(cwd)
	if len(args) > 0 && args[0] != "" {
		name = args[0]
	}

	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	_ = store.GetOrCreateProject(name, cwd)
	if err := store.Save(); err != nil {
		return err
	}

	fmt.Println()
	ui.Print(ui.Success(fmt.Sprintf("Linked: %s → %s", name, cwd)))
	fmt.Println()
	ui.Print(ui.Info(fmt.Sprintf("Run 'frank serve' from %s to start serving.", cwd)))
	fmt.Println()

	return nil
}
