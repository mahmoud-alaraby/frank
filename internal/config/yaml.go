package config

import (
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// marshalYAML serialises a Config to YAML with human-friendly formatting.
func marshalYAML(cfg *Config, w io.Writer) error {
	// We build a clean ordered map so the output is predictable.
	doc := map[string]interface{}{
		"name":       cfg.Name,
		"php":        cfg.PHP,
		"default_env": cfg.DefaultEnv,
		"environments": buildEnvMap(cfg),
		"realtime":   buildRealtimeMap(cfg),
	}

	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return fmt.Errorf("encoding yaml: %w", err)
	}
	return enc.Close()
}

func buildEnvMap(cfg *Config) map[string]interface{} {
	m := make(map[string]interface{}, len(cfg.Environments))
	for name, env := range cfg.Environments {
		m[name] = map[string]interface{}{
			"env_file":     env.EnvFile,
			"db":           env.DB,
			"port":         env.Port,
			"admin_port":   env.AdminPort,
			"debug":        env.Debug,
			"worker_count": env.WorkerCount,
			"worker_script": env.WorkerScript,
		}
	}
	return m
}

func buildRealtimeMap(cfg *Config) map[string]interface{} {
	return map[string]interface{}{
		"enabled":    cfg.Realtime.Enabled,
		"provider":   cfg.Realtime.Provider,
		"port":       cfg.Realtime.Port,
		"jwt_secret": cfg.Realtime.JWTSecret,
	}
}

// InlineYAML returns a compact string representation of the config for display.
func InlineYAML(cfg *Config) string {
	var sb strings.Builder
	_ = marshalYAML(cfg, &sb)
	return sb.String()
}
