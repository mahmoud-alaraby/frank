package cmd

import (
	"fmt"
	"os"

	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string
var envFlag string
var verbose bool

var rootCmd = &cobra.Command{
	Use:   "frank",
	Short: "Frank — Local dev environment manager built on FrankenPHP",
	Long: ui.Banner(),
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute is the main entry point called from main.go
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		ui.Error(err.Error())
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: .frank.yaml)")
	rootCmd.PersistentFlags().StringVar(&envFlag, "env", "", "target environment (local|staging|production)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")

	rootCmd.AddCommand(
		initCmd,
		serveCmd,
		envCmd,
		switchCmd,
		restartCmd,
		statusCmd,
		parkCmd,
		linkCmd,
		logsCmd,
		installCmd,
		enableCmd,
	)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName(".frank")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Fprintln(os.Stderr, ui.Warn("No .frank.yaml found. Run 'frank init' to create one."))
		}
	}
}
