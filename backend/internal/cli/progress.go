package cli

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// ProgressReporter defines the interface for progress reporting.
type ProgressReporter interface {
	Start(phase string, totalSteps int)
	Update(currentStep int, message string, metric string)
	Complete(message string)
	Error(message string)
}

// CLIProgress represents the current progress state.
type CLIProgress struct {
	Phase           string        `json:"phase"`
	CurrentStep     int           `json:"current_step"`
	TotalSteps      int           `json:"total_steps"`
	PercentComplete float64       `json:"percent_complete"`
	Message         string        `json:"message"`
	CurrentMetric   string        `json:"current_metric"`
	ElapsedTime     time.Duration `json:"elapsed_time"`
	EstimatedETA    time.Duration `json:"estimated_eta"`
}

// TerminalProgress implements ProgressReporter for terminal output.
type TerminalProgress struct {
	mu          sync.Mutex
	progress    CLIProgress
	startTime   time.Time
	noColor     bool
	lastUpdate  time.Time
	updateInterval time.Duration

	// Styles
	progressStyle lipgloss.Style
	metricStyle   lipgloss.Style
	hintStyle     lipgloss.Style
}

// NewTerminalProgress creates a new terminal progress reporter.
func NewTerminalProgress(noColor bool) *TerminalProgress {
	tp := &TerminalProgress{
		noColor:        noColor,
		updateInterval: 500 * time.Millisecond,
	}

	if !noColor {
		tp.progressStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
		tp.metricStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("220")).Bold(true)
		tp.hintStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	}

	return tp
}

// Start begins a new progress phase.
func (tp *TerminalProgress) Start(phase string, totalSteps int) {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	tp.startTime = time.Now()
	tp.lastUpdate = time.Now()
	tp.progress = CLIProgress{
		Phase:      phase,
		TotalSteps: totalSteps,
	}

	tp.render()
}

// Update updates the current progress.
func (tp *TerminalProgress) Update(currentStep int, message string, metric string) {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	// Rate limit updates to 500ms per NFR-002
	if time.Since(tp.lastUpdate) < tp.updateInterval {
		return
	}

	tp.progress.CurrentStep = currentStep
	tp.progress.Message = message
	tp.progress.CurrentMetric = metric
	tp.progress.ElapsedTime = time.Since(tp.startTime)

	if tp.progress.TotalSteps > 0 {
		tp.progress.PercentComplete = float64(currentStep) / float64(tp.progress.TotalSteps) * 100
		
		// Calculate ETA
		if currentStep > 0 {
			elapsed := time.Since(tp.startTime)
			remaining := float64(tp.progress.TotalSteps-currentStep) / float64(currentStep)
			tp.progress.EstimatedETA = time.Duration(float64(elapsed) * remaining)
		}
	}

	tp.lastUpdate = time.Now()
	tp.render()
}

// Complete marks the progress as complete.
func (tp *TerminalProgress) Complete(message string) {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	tp.progress.PercentComplete = 100
	tp.progress.Message = message
	tp.progress.ElapsedTime = time.Since(tp.startTime)
	tp.progress.EstimatedETA = 0

	tp.renderComplete()
}

// Error displays an error message.
func (tp *TerminalProgress) Error(message string) {
	tp.mu.Lock()
	defer tp.mu.Unlock()

	fmt.Printf("\r\033[K") // Clear line
	fmt.Printf("✗ Error: %s\n", message)
}

// render renders the progress bar to the terminal.
func (tp *TerminalProgress) render() {
	// Clear line and move cursor to beginning
	fmt.Printf("\r\033[K")

	// Build progress bar
	barWidth := 20
	filled := int(tp.progress.PercentComplete / 100 * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	// Format elapsed time
	elapsed := formatDuration(tp.progress.ElapsedTime)
	eta := formatDuration(tp.progress.EstimatedETA)

	// Build output line
	var line string
	if tp.noColor {
		line = fmt.Sprintf("[%s] %.0f%% | %s",
			bar,
			tp.progress.PercentComplete,
			tp.progress.Phase)
	} else {
		line = fmt.Sprintf("[%s] %.0f%% | %s",
			tp.progressStyle.Render(bar),
			tp.progress.PercentComplete,
			tp.progress.Phase)
	}

	if tp.progress.CurrentMetric != "" {
		if tp.noColor {
			line += fmt.Sprintf(" | %s", tp.progress.CurrentMetric)
		} else {
			line += fmt.Sprintf(" | %s", tp.metricStyle.Render(tp.progress.CurrentMetric))
		}
	}

	line += fmt.Sprintf(" | Elapsed: %s", elapsed)
	if tp.progress.EstimatedETA > 0 {
		line += fmt.Sprintf(" | ETA: %s", eta)
	}

	fmt.Print(line)
}

// renderComplete renders the completion message.
func (tp *TerminalProgress) renderComplete() {
	fmt.Printf("\r\033[K") // Clear line
	elapsed := formatDuration(tp.progress.ElapsedTime)
	fmt.Printf("✓ %s (completed in %s)\n", tp.progress.Message, elapsed)
}

// RenderHint displays the cancellation hint.
func (tp *TerminalProgress) RenderHint() {
	if tp.noColor {
		fmt.Println("\nPress Ctrl+C to cancel...")
	} else {
		fmt.Println("\n" + tp.hintStyle.Render("Press Ctrl+C to cancel..."))
	}
}

// formatDuration formats a duration as MM:SS.
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	return fmt.Sprintf("%02d:%02d", m, s)
}

// ProgressCallback is a callback function for progress updates.
type ProgressCallback func(phase string, current, total int, percent float64, metric string)

// NullProgress is a no-op progress reporter for quiet mode.
type NullProgress struct{}

func (np *NullProgress) Start(phase string, totalSteps int)                  {}
func (np *NullProgress) Update(currentStep int, message string, metric string) {}
func (np *NullProgress) Complete(message string)                              {}
func (np *NullProgress) Error(message string)                                 {}
