package config

// ── Top-level config ──────────────────────────────────────────────────────────

// Config represents the full .frank.yaml file.
type Config struct {
	Name         string                  `yaml:"name"         mapstructure:"name"`
	PHP          string                  `yaml:"php"          mapstructure:"php"`
	DefaultEnv   string                  `yaml:"default_env"  mapstructure:"default_env"`
	Environments map[string]*Environment `yaml:"environments" mapstructure:"environments"`
	Realtime     RealtimeConfig          `yaml:"realtime"     mapstructure:"realtime"`
}

// ── Environment ───────────────────────────────────────────────────────────────

// Environment describes a single runtime context (local, staging, production …).
type Environment struct {
	// EnvFile is the path to the .env file for this environment, relative to project root.
	EnvFile string `yaml:"env_file" mapstructure:"env_file"`

	// DB is the MySQL database name to use. Auto-derived if empty:
	//   <project>_<env>
	DB string `yaml:"db" mapstructure:"db"`

	// Port is the HTTP port FrankenPHP will listen on. Auto-allocated if 0.
	Port int `yaml:"port" mapstructure:"port"`

	// AdminPort is the Caddy admin API port. Auto-allocated if 0.
	AdminPort int `yaml:"admin_port" mapstructure:"admin_port"`

	// Debug enables PHP error display and verbose logging.
	Debug bool `yaml:"debug" mapstructure:"debug"`

	// WorkerCount is the number of FrankenPHP worker threads.
	// Defaults to runtime.NumCPU().
	WorkerCount int `yaml:"worker_count" mapstructure:"worker_count"`

	// PHP overrides the top-level PHP version for this specific environment.
	PHP string `yaml:"php" mapstructure:"php"`

	// WorkerScript is the PHP worker entrypoint. Defaults to frankenphp-worker.php.
	WorkerScript string `yaml:"worker_script" mapstructure:"worker_script"`
}

// ── Realtime ──────────────────────────────────────────────────────────────────

// RealtimeConfig holds Mercure hub settings.
type RealtimeConfig struct {
	Enabled    bool   `yaml:"enabled"   mapstructure:"enabled"`
	Provider   string `yaml:"provider"  mapstructure:"provider"`
	Port       int    `yaml:"port"      mapstructure:"port"`
	JWTSecret  string `yaml:"jwt_secret" mapstructure:"jwt_secret"`
}

// ── Defaults ──────────────────────────────────────────────────────────────────

// DefaultConfig returns a sensible starter config for frank init.
func DefaultConfig(projectName string) *Config {
	return &Config{
		Name:       projectName,
		PHP:        "8.3",
		DefaultEnv: "local",
		Environments: map[string]*Environment{
			"local": {
				EnvFile:      ".env",
				DB:           projectName + "_local",
				Port:         8000,
				AdminPort:    8100,
				Debug:        true,
				WorkerCount:  4,
				WorkerScript: "frankenphp-worker.php",
			},
			"staging": {
				EnvFile:      ".env.staging",
				DB:           projectName + "_staging",
				Port:         8001,
				AdminPort:    8101,
				Debug:        false,
				WorkerCount:  2,
				WorkerScript: "frankenphp-worker.php",
			},
		},
		Realtime: RealtimeConfig{
			Enabled:  false,
			Provider: "mercure",
			Port:     3000,
		},
	}
}

// EffectivePHP returns the PHP version for an environment, falling back to project-level.
func (c *Config) EffectivePHP(envName string) string {
	if env, ok := c.Environments[envName]; ok && env.PHP != "" {
		return env.PHP
	}
	if c.PHP != "" {
		return c.PHP
	}
	return "8.3"
}

// EffectiveDB returns the DB name for an environment, auto-deriving it if unset.
func (c *Config) EffectiveDB(envName string) string {
	if env, ok := c.Environments[envName]; ok && env.DB != "" {
		return env.DB
	}
	return c.Name + "_" + envName
}
