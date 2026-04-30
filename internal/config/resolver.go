package config

import (
	"strings"
)

// ResolveEnv determines the target environment using the strict priority chain:
//
//  1. cliFlag    — --env= CLI override (highest)
//  2. cfg.DefaultEnv — .frank.yaml default_env key
//  3. tldHint    — domain TLD hint (.test/.dev/.prod) — HINT ONLY
//  4. "local"    — hard fallback (lowest)
//
// The returned ResolvedEnv carries both the name and its source for auditability.
func ResolveEnv(cliFlag, tldHint string, cfg *Config) ResolvedEnv {
	// 1. CLI override — absolute authority
	if cliFlag != "" {
		return ResolvedEnv{
			Name:   normalise(cliFlag),
			Source: SourceCLI,
		}
	}

	// 2. Project config default_env
	if cfg != nil && cfg.DefaultEnv != "" {
		return ResolvedEnv{
			Name:   normalise(cfg.DefaultEnv),
			Source: SourceConfig,
		}
	}

	// 3. TLD hint — UX convenience, never authoritative
	if name := tldToEnv(tldHint); name != "" {
		return ResolvedEnv{
			Name:   name,
			Source: SourceTLD,
		}
	}

	// 4. Hard default
	return ResolvedEnv{
		Name:   "local",
		Source: SourceDefault,
	}
}

// TLDFromHost extracts a TLD hint from a hostname string.
// e.g. "myapp.test" → ".test", "myapp.dev" → ".dev"
func TLDFromHost(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return ""
	}
	return "." + parts[len(parts)-1]
}

// tldToEnv maps a TLD string to an environment hint.
func tldToEnv(tld string) string {
	switch strings.ToLower(tld) {
	case ".test":
		return "local"
	case ".dev":
		return "staging"
	case ".prod", ".production":
		return "production"
	}
	return ""
}

func normalise(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ── ResolvedEnv ───────────────────────────────────────────────────────────────

// ResolvedEnv carries the resolved environment name and the source that determined it.
type ResolvedEnv struct {
	Name   string
	Source ResolutionSource
}

// ResolutionSource identifies which layer of the priority chain resolved the environment.
type ResolutionSource int

const (
	SourceCLI     ResolutionSource = iota // --env= flag
	SourceConfig                          // .frank.yaml default_env
	SourceTLD                             // TLD hint (.test/.dev/.prod)
	SourceDefault                         // hard fallback to "local"
)

func (s ResolutionSource) String() string {
	switch s {
	case SourceCLI:
		return "CLI flag"
	case SourceConfig:
		return "project config"
	case SourceTLD:
		return "TLD hint (advisory)"
	default:
		return "default"
	}
}
