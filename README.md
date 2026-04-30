# Frank

> **Local dev environment manager built on FrankenPHP**

Frank gives you isolated, concurrent PHP environments — local, staging, production — with zero manual configuration.

---

## Features

- 🔀 **Multi-environment isolation** — separate `.env`, database, and FrankenPHP instance per environment
- ⚡ **FrankenPHP worker mode** — production-speed PHP without boot overhead  
- 🧠 **Smart env resolution** — CLI flag → config → TLD hint → default
- 🗄️ **Auto DB provisioning** — `myapp_local`, `myapp_staging`, `myapp_production` created automatically
- 📦 **Zero-config install** — `frank install frankenphp` downloads the right binary for your OS
- 🔴 **Real-time via Mercure** — `frank enable realtime` for SSE/WebSocket events
- 🎨 **Rich CLI output** — lipgloss-powered styled terminal UI

---

## Quick Start

```bash
# Install Frank binary
# (build from source for now)
go build -o frank.exe .

# Initialise a project
cd my-laravel-app
frank init

# Start local environment
frank serve

# Start staging environment  
frank serve --env=staging

# Start ALL environments concurrently
frank serve --all
```

---

## Commands

| Command | Description |
|---|---|
| `frank init` | Scaffold `.frank.yaml` in current directory |
| `frank serve [--env=] [--all]` | Start FrankenPHP for environment(s) |
| `frank env list` | List environments with status |
| `frank env create <name>` | Create new environment |
| `frank switch <env>` | Change default environment |
| `frank restart [--env=]` | Restart FrankenPHP instance(s) |
| `frank status` | Show ports, PIDs, and status |
| `frank logs [--env=] [-f]` | View/tail environment logs |
| `frank park` | Register directory for auto-discovery |
| `frank link [name]` | Link current dir as Frank project |
| `frank install php@8.3` | Install PHP version |
| `frank install composer` | Install Composer |
| `frank install frankenphp` | Install/update FrankenPHP binary |
| `frank install redis` | Register Redis service |
| `frank install mercure` | Install Mercure hub |
| `frank install mailhog` | Install MailHog |
| `frank enable realtime` | Enable Mercure real-time support |

---

## `.frank.yaml` Schema

```yaml
name: my-app
php: "8.3"
default_env: local

environments:
  local:
    env_file: .env
    db: my-app_local
    port: 8000
    admin_port: 8100
    debug: true
    worker_count: 4
    worker_script: frankenphp-worker.php

  staging:
    env_file: .env.staging
    db: my-app_staging
    port: 8001
    admin_port: 8101
    debug: false
    worker_count: 2

  production:
    env_file: .env.production
    db: my-app_production
    port: 8002
    admin_port: 8102
    debug: false
    worker_count: 8

realtime:
  enabled: false
  provider: mercure
  port: 3000
```

---

## Environment Resolution (Strict Order)

```
1. CLI  --env=staging          ← absolute authority
2. .frank.yaml  default_env    ← project config
3. TLD hint  .test/.dev/.prod  ← advisory only, never authoritative
4. fallback → local
```

> **Multi-tenant safety:** Frank never modifies application-level routing. It only controls which PHP runtime receives a request — your subdomain-based multi-tenancy works transparently.

---

## Global State

Frank stores its state at `~/.frank/`:

```
~/.frank/
  registry.json     — project index, running instances, installed tools
  bin/              — frankenphp, composer binaries
  php/              — installed PHP versions
  pids/             — PID files per project+environment
  logs/             — FrankenPHP output logs
  caddyfiles/       — generated Caddyfiles
```

---

## Building

```bash
# Requirements: Go 1.22+
go mod tidy
go build -o frank.exe -ldflags="-s -w" .
```

---

## Architecture

```
frank/
├── cmd/            cobra command definitions
├── internal/
│   ├── config/     .frank.yaml loader + env resolver
│   ├── env/        environment manager + .env reader
│   ├── runtime/    FrankenPHP process engine
│   ├── registry/   global state store
│   └── ui/         lipgloss output + spinners
└── pkg/portalloc/  TCP port allocator
```
