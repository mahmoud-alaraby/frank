package runtime

import (
	"fmt"
	"strings"
	"text/template"
	"bytes"
	"runtime"
)

// CaddyfileOptions holds all parameters needed to generate a Caddyfile for one environment.
type CaddyfileOptions struct {
	ProjectName  string
	EnvName      string
	ProjectRoot  string
	Port         int
	AdminPort    int
	WorkerScript string
	WorkerCount  int
	Debug        bool
	EnvFile      string // path to .env file (unused by Caddy but recorded in comment)
}

const caddyfileTemplate = `# Frank — generated Caddyfile
# Project: {{.ProjectName}} | Environment: {{.EnvName}}
# DO NOT EDIT MANUALLY — managed by Frank

{
    admin localhost:{{.AdminPort}}
    auto_https off
    {{- if .Debug}}
    debug
    {{- end}}
}

:{{.Port}} {
    root * {{.ProjectRoot | escapePath}}

    # FrankenPHP worker mode
    php_server {
        worker {
            file      {{.WorkerScript | escapePath}}
            num       {{.WorkerCount}}
        }
    }

    # Compression
    encode zstd br gzip

    # Static file serving (FrankenPHP handles PHP, Caddy handles static)
    file_server

    # Access logs
    log {
        output stdout
        format console
        level {{if .Debug}}DEBUG{{else}}INFO{{end}}
    }
}
`

// GenerateCaddyfile renders a Caddyfile for the given options.
func GenerateCaddyfile(opts CaddyfileOptions) (string, error) {
	funcMap := template.FuncMap{
		"escapePath": escapePath,
	}

	tmpl, err := template.New("caddyfile").Funcs(funcMap).Parse(caddyfileTemplate)
	if err != nil {
		return "", fmt.Errorf("parsing caddyfile template: %w", err)
	}

	// Default worker count
	if opts.WorkerCount == 0 {
		opts.WorkerCount = 4
	}

	// Default worker script
	if opts.WorkerScript == "" {
		opts.WorkerScript = opts.ProjectRoot + pathSep() + "frankenphp-worker.php"
	} else if !strings.HasPrefix(opts.WorkerScript, "/") && !strings.HasPrefix(opts.WorkerScript, opts.ProjectRoot) {
		opts.WorkerScript = opts.ProjectRoot + pathSep() + opts.WorkerScript
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, opts); err != nil {
		return "", fmt.Errorf("rendering caddyfile: %w", err)
	}
	return buf.String(), nil
}

// escapePath makes a path safe for use inside a Caddyfile.
// On Windows, backslashes are converted to forward slashes and
// paths with spaces are quoted.
func escapePath(p string) string {
	// Normalise separators
	p = strings.ReplaceAll(p, "\\", "/")
	if strings.Contains(p, " ") {
		return `"` + p + `"`
	}
	return p
}

func pathSep() string {
	if runtime.GOOS == "windows" {
		return "\\"
	}
	return "/"
}
