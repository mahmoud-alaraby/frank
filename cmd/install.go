package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/frankdev/frank/internal/registry"
	"github.com/frankdev/frank/internal/ui"
	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install <target>",
	Short: "Install PHP, Composer, FrankenPHP, or a service",
	Long: `Downloads and installs the specified target into the Frank toolchain.

Targets:
  php@8.3       Install PHP version 8.3
  php@8.2       Install PHP version 8.2
  composer      Install Composer
  frankenphp    Install/update FrankenPHP binary
  redis         Install Redis (service)
  mailhog       Install MailHog (email testing)
  mercure       Install Mercure (real-time hub)`,
	Example: `  frank install php@8.3
  frank install composer
  frank install frankenphp`,
	Args: cobra.ExactArgs(1),
	RunE: runInstall,
}

func runInstall(cmd *cobra.Command, args []string) error {
	target := strings.ToLower(strings.TrimSpace(args[0]))

	frankDir, err := registry.FrankDir()
	if err != nil {
		return err
	}

	store, err := registry.Open()
	if err != nil {
		return fmt.Errorf("opening registry: %w", err)
	}

	fmt.Println()
	ui.Print(ui.Header("Installing " + target))
	ui.Print(ui.Divider())
	fmt.Println()

	switch {
	case strings.HasPrefix(target, "php@"):
		version := strings.TrimPrefix(target, "php@")
		return installPHP(frankDir, version, store)

	case target == "composer":
		return installComposer(frankDir, store)

	case target == "frankenphp":
		return installFrankenPHP(frankDir, store)

	case target == "redis", target == "mailhog", target == "mercure":
		return installService(target, frankDir, store)

	default:
		return fmt.Errorf("unknown install target: %s\nRun 'frank install --help' for available targets", target)
	}
}

// ── PHP ───────────────────────────────────────────────────────────────────────

func installPHP(frankDir, version string, store *registry.Store) error {
	phpDir := filepath.Join(frankDir, "php", version)
	if err := os.MkdirAll(phpDir, 0755); err != nil {
		return err
	}

	return ui.RunWithSpinner(fmt.Sprintf("Installing PHP %s…", version), func() error {
		url := phpDownloadURL(version)
		if url == "" {
			return fmt.Errorf("no download URL found for PHP %s on %s/%s", version, runtime.GOOS, runtime.GOARCH)
		}
		destFile := filepath.Join(phpDir, phpArchiveName(version))
		if err := downloadFile(url, destFile); err != nil {
			return fmt.Errorf("downloading PHP: %w", err)
		}
		store.AddPHPVersion(version)
		_ = store.Save()
		return nil
	})
}

func phpDownloadURL(version string) string {
	if runtime.GOOS == "windows" {
		// Windows PHP NTS builds from windows.php.net
		// e.g. https://windows.php.net/downloads/releases/php-8.3.x-nts-Win32-vs16-x64.zip
		// We use a known stable pattern; real implementation would scrape the page.
		return fmt.Sprintf(
			"https://windows.php.net/downloads/releases/php-%s-nts-Win32-vs16-x64.zip",
			version,
		)
	}
	return "" // Stub — Linux/Mac would use OS package managers or shivammathur/php
}

func phpArchiveName(version string) string {
	if runtime.GOOS == "windows" {
		return "php-" + version + "-nts-Win32-vs16-x64.zip"
	}
	return "php-" + version + ".tar.gz"
}

// ── Composer ──────────────────────────────────────────────────────────────────

func installComposer(frankDir string, store *registry.Store) error {
	binDir := filepath.Join(frankDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return err
	}

	pharPath := filepath.Join(binDir, "composer.phar")

	return ui.RunSteps([]ui.Step{
		{
			Label: "Downloading composer.phar from getcomposer.org…",
			Fn: func() error {
				return downloadFile("https://getcomposer.org/composer.phar", pharPath)
			},
		},
		{
			Label: "Creating composer wrapper…",
			Fn: func() error {
				return createComposerWrapper(binDir, pharPath)
			},
		},
	})
}

func createComposerWrapper(binDir, pharPath string) error {
	if runtime.GOOS == "windows" {
		bat := fmt.Sprintf("@echo off\r\nphp \"%s\" %%*\r\n", pharPath)
		return os.WriteFile(filepath.Join(binDir, "composer.bat"), []byte(bat), 0755)
	}
	sh := fmt.Sprintf("#!/bin/sh\nexec php \"%s\" \"$@\"\n", pharPath)
	return os.WriteFile(filepath.Join(binDir, "composer"), []byte(sh), 0755)
}

// ── FrankenPHP ────────────────────────────────────────────────────────────────

func installFrankenPHP(frankDir string, store *registry.Store) error {
	binDir := filepath.Join(frankDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		return err
	}

	url := frankenPHPDownloadURL()
	binName := "frankenphp"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	destPath := filepath.Join(binDir, binName)

	return ui.RunSteps([]ui.Step{
		{
			Label: fmt.Sprintf("Downloading FrankenPHP (%s/%s)…", runtime.GOOS, runtime.GOARCH),
			Fn: func() error {
				if err := downloadFile(url, destPath); err != nil {
					return fmt.Errorf("downloading FrankenPHP: %w", err)
				}
				return nil
			},
		},
		{
			Label: "Setting permissions…",
			Fn: func() error {
				return os.Chmod(destPath, 0755)
			},
		},
	})
}

func frankenPHPDownloadURL() string {
	// Latest release from GitHub — real impl would hit the GitHub API for latest tag.
	const baseURL = "https://github.com/dunglas/frankenphp/releases/latest/download/"
	switch {
	case runtime.GOOS == "windows" && runtime.GOARCH == "amd64":
		return baseURL + "frankenphp-windows-x86_64.exe"
	case runtime.GOOS == "darwin" && runtime.GOARCH == "arm64":
		return baseURL + "frankenphp-mac-arm64"
	case runtime.GOOS == "darwin":
		return baseURL + "frankenphp-mac-x86_64"
	case runtime.GOARCH == "arm64":
		return baseURL + "frankenphp-linux-aarch64"
	default:
		return baseURL + "frankenphp-linux-x86_64"
	}
}

// ── Services ──────────────────────────────────────────────────────────────────

func installService(name, frankDir string, store *registry.Store) error {
	return ui.RunWithSpinner(fmt.Sprintf("Registering service: %s…", name), func() error {
		store.AddService(name)
		return store.Save()
	})
}

// ── HTTP helper ───────────────────────────────────────────────────────────────

func downloadFile(url, dest string) error {
	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d fetching %s", resp.StatusCode, url)
	}

	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	return err
}
