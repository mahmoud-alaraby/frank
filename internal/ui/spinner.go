package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── Spinner ───────────────────────────────────────────────────────────────────

type SpinnerModel struct {
	spinner spinner.Model
	message string
	done    bool
	err     error
}

func newSpinner(msg string) SpinnerModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(colorPrimary)
	return SpinnerModel{spinner: s, message: msg}
}

func (m SpinnerModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m SpinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, tea.Quit
	}
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

func (m SpinnerModel) View() string {
	if m.done {
		if m.err != nil {
			return Error(m.message) + "\n"
		}
		return Success(m.message) + "\n"
	}
	return fmt.Sprintf("  %s  %s\n", m.spinner.View(),
		lipgloss.NewStyle().Foreground(colorDimText).Render(m.message))
}

// RunWithSpinner executes fn while displaying a spinner, then shows result.
func RunWithSpinner(msg string, fn func() error) error {
	// Simple non-TUI fallback for non-interactive environments
	fmt.Print(Info(msg) + " … ")
	start := time.Now()
	err := fn()
	elapsed := time.Since(start).Round(time.Millisecond)
	if err != nil {
		fmt.Println(Error(fmt.Sprintf("failed (%s)", elapsed)))
		return err
	}
	fmt.Println(Success(fmt.Sprintf("done (%s)", elapsed)))
	return nil
}

// RunSteps executes a series of labelled steps sequentially.
func RunSteps(steps []Step) error {
	for _, step := range steps {
		if err := RunWithSpinner(step.Label, step.Fn); err != nil {
			return fmt.Errorf("step '%s' failed: %w", step.Label, err)
		}
	}
	return nil
}

// Step is a labelled unit of work used with RunSteps.
type Step struct {
	Label string
	Fn    func() error
}
