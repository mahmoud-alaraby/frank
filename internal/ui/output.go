package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Colour palette ────────────────────────────────────────────────────────────

var (
	colorPrimary  = lipgloss.Color("#7C3AED") // violet-600
	colorAccent   = lipgloss.Color("#A78BFA") // violet-400
	colorSuccess  = lipgloss.Color("#10B981") // emerald-500
	colorWarning  = lipgloss.Color("#F59E0B") // amber-500
	colorError    = lipgloss.Color("#EF4444") // red-500
	colorMuted    = lipgloss.Color("#6B7280") // gray-500
	colorText     = lipgloss.Color("#F9FAFB") // gray-50
	colorDimText  = lipgloss.Color("#9CA3AF") // gray-400
	colorBorder   = lipgloss.Color("#374151") // gray-700
)

// ── Base styles ───────────────────────────────────────────────────────────────

var (
	boldStyle    = lipgloss.NewStyle().Bold(true)
	mutedStyle   = lipgloss.NewStyle().Foreground(colorMuted)
	primaryStyle = lipgloss.NewStyle().Foreground(colorPrimary).Bold(true)
	accentStyle  = lipgloss.NewStyle().Foreground(colorAccent)
	dimStyle     = lipgloss.NewStyle().Foreground(colorDimText)
)

// ── Prefix badges ─────────────────────────────────────────────────────────────

var (
	successBadge = lipgloss.NewStyle().
			Foreground(colorSuccess).
			Bold(true).
			Render("✓")

	errorBadge = lipgloss.NewStyle().
			Foreground(colorError).
			Bold(true).
			Render("✗")

	warnBadge = lipgloss.NewStyle().
			Foreground(colorWarning).
			Bold(true).
			Render("⚠")

	infoBadge = lipgloss.NewStyle().
			Foreground(colorAccent).
			Bold(true).
			Render("→")

	frankBadge = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true).
			Render("◆ frank")
)

// ── Message helpers ───────────────────────────────────────────────────────────

// Success prints a green success line.
func Success(msg string) string {
	return fmt.Sprintf("  %s  %s", successBadge, lipgloss.NewStyle().Foreground(colorSuccess).Render(msg))
}

// Error returns a red error string.
func Error(msg string) string {
	return fmt.Sprintf("  %s  %s", errorBadge, lipgloss.NewStyle().Foreground(colorError).Render(msg))
}

// Warn returns an amber warning string.
func Warn(msg string) string {
	return fmt.Sprintf("  %s  %s", warnBadge, lipgloss.NewStyle().Foreground(colorWarning).Render(msg))
}

// Info returns an info line.
func Info(msg string) string {
	return fmt.Sprintf("  %s  %s", infoBadge, msg)
}

// Label renders a key: value pair with styled key.
func Label(key, value string) string {
	k := lipgloss.NewStyle().Foreground(colorDimText).Render(key + ":")
	v := lipgloss.NewStyle().Foreground(colorText).Render(value)
	return fmt.Sprintf("     %s  %s", k, v)
}

// Header renders a section header.
func Header(title string) string {
	return primaryStyle.Render("  " + title)
}

// Divider renders a muted horizontal rule.
func Divider() string {
	return mutedStyle.Render("  " + strings.Repeat("─", 48))
}

// Env renders an environment name with appropriate colour.
func Env(name string) string {
	switch name {
	case "production", "prod":
		return lipgloss.NewStyle().Foreground(colorError).Bold(true).Render(name)
	case "staging":
		return lipgloss.NewStyle().Foreground(colorWarning).Bold(true).Render(name)
	default:
		return lipgloss.NewStyle().Foreground(colorSuccess).Bold(true).Render(name)
	}
}

// Status renders a running/stopped badge.
func Status(running bool) string {
	if running {
		return lipgloss.NewStyle().Foreground(colorSuccess).Render("● running")
	}
	return lipgloss.NewStyle().Foreground(colorMuted).Render("○ stopped")
}

// Port renders a port number.
func Port(p int) string {
	return accentStyle.Render(fmt.Sprintf(":%d", p))
}

// Print is a convenience wrapper that writes directly to stdout.
func Print(s string) {
	fmt.Println(s)
}

// Banner returns the ASCII art banner for the root command.
func Banner() string {
	art := `
  ███████╗██████╗  █████╗ ███╗   ██╗██╗  ██╗
  ██╔════╝██╔══██╗██╔══██╗████╗  ██║██║ ██╔╝
  █████╗  ██████╔╝███████║██╔██╗ ██║█████╔╝
  ██╔══╝  ██╔══██╗██╔══██║██║╚██╗██║██╔═██╗
  ██║     ██║  ██║██║  ██║██║ ╚████║██║  ██╗
  ╚═╝     ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝  ╚═╝`

	title := lipgloss.NewStyle().
		Foreground(colorPrimary).
		Bold(true).
		Render(art)

	sub := lipgloss.NewStyle().
		Foreground(colorDimText).
		Render("  Local dev environment manager • powered by FrankenPHP\n")

	return title + "\n" + sub
}

// Table renders a simple 2-column table.
func Table(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}

	var sb strings.Builder
	colW := 20

	headerStyle := lipgloss.NewStyle().Foreground(colorDimText).Bold(true)
	cellStyle := lipgloss.NewStyle().Foreground(colorText)

	for i, row := range rows {
		sb.WriteString("  ")
		for _, cell := range row {
			style := cellStyle
			if i == 0 {
				style = headerStyle
			}
			padded := fmt.Sprintf("%-*s", colW, cell)
			sb.WriteString(style.Render(padded))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// BoxMessage renders a boxed message block.
func BoxMessage(title, body string) string {
	box := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(52)

	inner := fmt.Sprintf("%s\n\n%s",
		lipgloss.NewStyle().Foreground(colorAccent).Bold(true).Render(title),
		lipgloss.NewStyle().Foreground(colorDimText).Render(body),
	)
	return box.Render(inner)
}

// FrankBadge returns the frank brand badge string.
func FrankBadge() string { return frankBadge }
