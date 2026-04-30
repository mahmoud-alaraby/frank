package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Load reads .frank.yaml from the current directory (or cfgFile if provided).
// Returns ErrNotFound if no config file exists.
func Load(cfgFile string) (*Config, error) {
	v := viper.New()

	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	} else {
		v.SetConfigName(".frank")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("reading .frank.yaml: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parsing .frank.yaml: %w", err)
	}

	// Ensure environments map is never nil
	if cfg.Environments == nil {
		cfg.Environments = make(map[string]*Environment)
	}

	// Apply project-level defaults to each environment
	applyDefaults(&cfg)

	return &cfg, nil
}

// MustLoad is like Load but panics on error. Useful during development.
func MustLoad(cfgFile string) *Config {
	cfg, err := Load(cfgFile)
	if err != nil {
		panic(err)
	}
	return cfg
}

// Save writes a Config struct back to .frank.yaml in the given directory.
func Save(cfg *Config, dir string) error {
	path := filepath.Join(dir, ".frank.yaml")
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating .frank.yaml: %w", err)
	}
	defer f.Close()

	return marshalYAML(cfg, f)
}

// applyDefaults fills in zero values from config-level defaults.
func applyDefaults(cfg *Config) {
	if cfg.DefaultEnv == "" {
		cfg.DefaultEnv = "local"
	}
	if cfg.PHP == "" {
		cfg.PHP = "8.3"
	}
	for name, env := range cfg.Environments {
		if env.DB == "" {
			env.DB = cfg.Name + "_" + name
		}
		if env.EnvFile == "" {
			if name == "local" {
				env.EnvFile = ".env"
			} else {
				env.EnvFile = ".env." + name
			}
		}
		if env.WorkerCount == 0 {
			env.WorkerCount = 4
		}
		if env.WorkerScript == "" {
			env.WorkerScript = "frankenphp-worker.php"
		}
	}
}

// ErrNotFound is returned when no .frank.yaml exists in the current directory.
var ErrNotFound = fmt.Errorf("no .frank.yaml found — run 'frank init' first")
