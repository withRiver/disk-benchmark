package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"disk-benchmark/internal/models"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// testResultMsg is sent when a test completes.
type testResultMsg struct {
	result *models.BenchmarkResult
	err    error
}

// tickMsg is sent periodically to update the UI during test execution.
type tickMsg time.Time

// MenuType represents the current menu state.
type MenuType int

const (
	MenuMain MenuType = iota
	MenuTestSelect
	MenuPathSelect
	MenuConfigEdit
	MenuFileSizeSelect
	MenuRunning
	MenuResults
)

// Available paths for testing
var availablePaths = []string{"/tmp", "/data/workspace"}

// InteractiveState holds the interactive mode state.
type InteractiveState struct {
	CurrentMenu  MenuType
	SelectedTest string
	SelectedPath string
	Config       *models.TestConfig
	IsRunning    bool
	LastResult   *models.BenchmarkResult
	Error        string
}

// InteractiveMode manages the interactive TUI.
type InteractiveMode struct {
	app     *App
	noColor bool
	state   InteractiveState

	// Styles
	titleStyle     lipgloss.Style
	menuStyle      lipgloss.Style
	selectedStyle  lipgloss.Style
	helpStyle      lipgloss.Style
	errorStyle     lipgloss.Style

	// Test execution
	testCtx    context.Context
	testCancel context.CancelFunc
}

// NewInteractiveMode creates a new interactive mode instance.
func NewInteractiveMode(app *App, noColor bool) *InteractiveMode {
	// Use smaller defaults for interactive mode (faster testing)
	config := models.DefaultTestConfig()
	config.FileSize = 2 * 1024 * 1024 * 1024 // 2GB
	config.Iterations = 1                 // 1 iteration for quick testing
	config.BlockSize = 1024 * 1024        // 1MB block size for bandwidth tests

	im := &InteractiveMode{
		app:     app,
		noColor: noColor,
		state: InteractiveState{
			CurrentMenu: MenuMain,
			Config:      config,
		},
	}

	if !noColor {
		im.titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86")).
			MarginBottom(1)

		im.menuStyle = lipgloss.NewStyle().
			PaddingLeft(2)

		im.selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true)

		im.helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

		im.errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))
	}

	return im
}

// Run starts the interactive mode.
func (im *InteractiveMode) Run() error {
	// Check if stdin is a terminal
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return fmt.Errorf("interactive mode requires a terminal. Use 'disk-benchmark run --help' for command-line usage")
	}

	p := tea.NewProgram(im.newModel(), tea.WithAltScreen())
	_, err := p.Run()
	// Cleanup any running test on exit
	if im.testCancel != nil {
		im.testCancel()
	}
	return err
}

// model is the bubbletea model for interactive mode.
type model struct {
	im           *InteractiveMode
	cursor       int
	choices      []string
	pathIndex    int // for path selection with left/right keys
	quitting     bool
	spinnerFrame int
	startTime    time.Time
}

func (im *InteractiveMode) newModel() model {
	return model{
		im:      im,
		choices: im.getMenuChoices(),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case testResultMsg:
		// Test completed
		m.im.state.IsRunning = false
		if msg.err != nil {
			m.im.state.Error = msg.err.Error()
			m.im.state.CurrentMenu = MenuConfigEdit
			m.choices = m.im.getMenuChoices()
			m.cursor = 0
		} else {
			m.im.state.LastResult = msg.result
			m.im.state.CurrentMenu = MenuResults
			m.choices = m.im.getMenuChoices()
			m.cursor = 0
		}
		return m, nil

	case tickMsg:
		// Update spinner during test execution
		if m.im.state.IsRunning {
			m.spinnerFrame++
			return m, tickCmd()
		}
		return m, nil

	case tea.KeyMsg:
		// If running a test, only allow cancel
		if m.im.state.IsRunning {
			switch msg.String() {
			case "ctrl+c", "esc", "q":
				// Cancel the running test
				if m.im.testCancel != nil {
					m.im.testCancel()
				}
				m.im.state.IsRunning = false
				m.im.state.Error = "Test cancelled by user"
				m.im.state.CurrentMenu = MenuConfigEdit
				m.choices = m.im.getMenuChoices()
				m.cursor = 0
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q":
			if m.im.state.CurrentMenu == MenuMain {
				m.quitting = true
				return m, tea.Quit
			}
			// Go back to main menu
			m.im.state.CurrentMenu = MenuMain
			m.im.state.Error = ""
			m.choices = m.im.getMenuChoices()
			m.cursor = 0
			return m, nil

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case "left", "h":
			if m.im.state.CurrentMenu == MenuPathSelect && m.pathIndex > 0 {
				m.pathIndex--
			}

		case "right", "l":
			if m.im.state.CurrentMenu == MenuPathSelect && m.pathIndex < len(availablePaths)-1 {
				m.pathIndex++
			}

		case "enter":
			return m.handleEnter()

		case "esc":
			if m.im.state.CurrentMenu != MenuMain {
				m.im.state.CurrentMenu = MenuMain
				m.im.state.Error = ""
				m.choices = m.im.getMenuChoices()
				m.cursor = 0
			}
		}
	}

	return m, nil
}

// tickCmd returns a command that sends a tick message after a delay.
func tickCmd() tea.Cmd {
	return tea.Tick(200*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.im.state.CurrentMenu {
	case MenuMain:
		switch m.cursor {
		case 0: // Run Test
			m.im.state.CurrentMenu = MenuTestSelect
			m.choices = m.im.getMenuChoices()
			m.cursor = 0
		case 1: // View Help
			// Show help inline
			m.im.state.Error = "Use arrow keys to navigate, Enter to select, q to quit"
		case 2: // Exit
			m.quitting = true
			return m, tea.Quit
		}

	case MenuTestSelect:
		testTypes := []string{"bandwidth", "blocksize", "iops", "latency", "memory_compare", "full"}
		if m.cursor < len(testTypes) {
			m.im.state.SelectedTest = testTypes[m.cursor]
			m.im.state.CurrentMenu = MenuPathSelect
			m.pathIndex = 0 // Default to first path
			m.choices = m.im.getMenuChoices()
		}

	case MenuPathSelect:
		path := availablePaths[m.pathIndex]
		if err := ValidatePath(path); err != nil {
			m.im.state.Error = err.Error()
			return m, nil
		}
		m.im.state.SelectedPath = path
		m.im.state.Config.DiskPath = path
		m.im.state.CurrentMenu = MenuConfigEdit
		m.choices = m.im.getMenuChoices()
		m.cursor = 0

	case MenuConfigEdit:
		switch m.cursor {
		case 0: // Run with current settings
			return m.runTest()
		case 1: // Change file size
			m.im.state.CurrentMenu = MenuFileSizeSelect
			m.choices = m.im.getMenuChoices()
			m.cursor = 0
		case 2: // Back
			m.im.state.CurrentMenu = MenuTestSelect
			m.choices = m.im.getMenuChoices()
			m.cursor = 0
		}

	case MenuFileSizeSelect:
		// File size options
		sizes := []int64{
			64 * 1024 * 1024,   // 64MB
			128 * 1024 * 1024,  // 128MB
			256 * 1024 * 1024,  // 256MB
			512 * 1024 * 1024,  // 512MB
			1024 * 1024 * 1024, // 1GB
			2 * 1024 * 1024 * 1024, // 2GB
			4 * 1024 * 1024 * 1024, // 4GB
		}
		if m.cursor < len(sizes) {
			m.im.state.Config.FileSize = sizes[m.cursor]
		}
		m.im.state.CurrentMenu = MenuConfigEdit
		m.choices = m.im.getMenuChoices()
		m.cursor = 0

	case MenuResults:
		switch m.cursor {
		case 0: // Save Results
			if m.im.state.LastResult != nil {
				formatter := &JSONFormatter{}
				output, _ := formatter.Format(m.im.state.LastResult)
				outputPath := fmt.Sprintf("benchmark-result-%s.json", m.im.state.LastResult.GeneratedAt.Format("20060102-150405"))
				if err := WriteOutput(output, outputPath); err != nil {
					m.im.state.Error = fmt.Sprintf("Failed to save: %v", err)
				} else {
					m.im.state.Error = fmt.Sprintf("Results saved to: %s", outputPath)
				}
			}
		case 1: // Run Another Test
			m.im.state.CurrentMenu = MenuTestSelect
			m.im.state.LastResult = nil
			m.im.state.Error = ""
			m.choices = m.im.getMenuChoices()
			m.cursor = 0
		case 2: // Exit
			m.quitting = true
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m model) runTest() (tea.Model, tea.Cmd) {
	m.im.state.CurrentMenu = MenuRunning
	m.im.state.IsRunning = true
	m.im.state.Error = ""
	m.spinnerFrame = 0
	m.startTime = time.Now()

	// Create a cancellable context for the test
	ctx, cancel := context.WithCancel(context.Background())
	m.im.testCtx = ctx
	m.im.testCancel = cancel

	// Capture config for the goroutine
	config := *m.im.state.Config
	testType := m.im.state.SelectedTest

	// Start the test in background and also start the tick for UI updates
	testCmd := func() tea.Msg {
		// Use NullProgress in interactive mode to avoid terminal conflicts
		progress := &NullProgress{}
		runner := NewRunner(config, progress, true)

		result, err := runner.RunTest(ctx, testType)

		// Cleanup on error or cancellation
		if err != nil && result != nil {
			runner.Cleanup(result.TaskID)
		}

		return testResultMsg{result: result, err: err}
	}

	// Return both commands: start test and start tick
	return m, tea.Batch(testCmd, tickCmd())
}

func (m model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	var s strings.Builder

	// Title
	title := "Disk Benchmark - Interactive Mode"
	if m.im.noColor {
		s.WriteString("\n" + title + "\n\n")
	} else {
		s.WriteString(m.im.titleStyle.Render(title) + "\n")
	}

	// Menu content based on state
	switch m.im.state.CurrentMenu {
	case MenuMain:
		s.WriteString("Main Menu:\n\n")
		for i, choice := range m.choices {
			cursor := "  "
			if m.cursor == i {
				cursor = "> "
				if !m.im.noColor {
					choice = m.im.selectedStyle.Render(choice)
				}
			}
			s.WriteString(cursor + choice + "\n")
		}

	case MenuTestSelect:
		s.WriteString("Select Test Type:\n\n")
		for i, choice := range m.choices {
			cursor := "  "
			if m.cursor == i {
				cursor = "> "
				if !m.im.noColor {
					choice = m.im.selectedStyle.Render(choice)
				}
			}
			s.WriteString(cursor + choice + "\n")
		}

	case MenuPathSelect:
		s.WriteString("Select target directory:\n\n")
		s.WriteString("Use ←/→ arrow keys to switch, Enter to confirm\n\n")
		
		// Display path options
		for i, path := range availablePaths {
			if i == m.pathIndex {
				if m.im.noColor {
					s.WriteString(fmt.Sprintf("  [ %s ]  ", path))
				} else {
					s.WriteString(fmt.Sprintf("  [ %s ]  ", m.im.selectedStyle.Render(path)))
				}
			} else {
				s.WriteString(fmt.Sprintf("    %s    ", path))
			}
		}
		s.WriteString("\n")

	case MenuConfigEdit:
		s.WriteString(fmt.Sprintf("Test: %s | Path: %s\n\n", m.im.state.SelectedTest, m.im.state.SelectedPath))
		s.WriteString("Configuration:\n")
		s.WriteString(fmt.Sprintf("  File Size: %s\n", formatBytes(m.im.state.Config.FileSize)))
		s.WriteString(fmt.Sprintf("  Iterations: %d\n\n", m.im.state.Config.Iterations))
		
		for i, choice := range m.choices {
			cursor := "  "
			if m.cursor == i {
				cursor = "> "
				if !m.im.noColor {
					choice = m.im.selectedStyle.Render(choice)
				}
			}
			s.WriteString(cursor + choice + "\n")
		}

	case MenuFileSizeSelect:
		s.WriteString("Select file size for testing:\n\n")
		s.WriteString("(Larger sizes give more accurate results but take longer)\n\n")
		for i, choice := range m.choices {
			cursor := "  "
			if m.cursor == i {
				cursor = "> "
				if !m.im.noColor {
					choice = m.im.selectedStyle.Render(choice)
				}
			}
			s.WriteString(cursor + choice + "\n")
		}

	case MenuRunning:
		s.WriteString(fmt.Sprintf("Running %s test on %s...\n\n", m.im.state.SelectedTest, m.im.state.SelectedPath))
		
		// Spinner animation
		spinnerChars := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
		spinner := spinnerChars[m.spinnerFrame%len(spinnerChars)]
		
		// Elapsed time
		elapsed := time.Since(m.startTime).Round(time.Second)
		elapsedStr := fmt.Sprintf("%02d:%02d", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
		
		s.WriteString(fmt.Sprintf("%s Running... (Elapsed: %s)\n\n", spinner, elapsedStr))
		s.WriteString("Press Ctrl+C, ESC or q to cancel\n")

	case MenuResults:
		s.WriteString("Test Complete!\n\n")
		if m.im.state.LastResult != nil {
			formatter := &TableFormatter{NoColor: m.im.noColor}
			output, _ := formatter.Format(m.im.state.LastResult)
			s.WriteString(output)
		}
		s.WriteString("\n")
		for i, choice := range m.choices {
			cursor := "  "
			if m.cursor == i {
				cursor = "> "
				if !m.im.noColor {
					choice = m.im.selectedStyle.Render(choice)
				}
			}
			s.WriteString(cursor + choice + "\n")
		}
	}

	// Error message
	if m.im.state.Error != "" {
		if m.im.noColor {
			s.WriteString("\nError: " + m.im.state.Error + "\n")
		} else {
			s.WriteString("\n" + m.im.errorStyle.Render("Error: "+m.im.state.Error) + "\n")
		}
	}

	// Help
	help := "\n↑/↓: navigate • enter: select • q: quit • esc: back"
	if m.im.noColor {
		s.WriteString(help + "\n")
	} else {
		s.WriteString(m.im.helpStyle.Render(help) + "\n")
	}

	return s.String()
}

func (im *InteractiveMode) getMenuChoices() []string {
	switch im.state.CurrentMenu {
	case MenuMain:
		return []string{"Run Test", "View Help", "Exit"}
	case MenuTestSelect:
		return []string{
			"Bandwidth - Sequential read/write speed",
			"Block Size - Optimal block size detection",
			"IOPS - Random I/O operations per second",
			"Latency - I/O latency distribution",
			"Memory Compare - Memory vs disk comparison",
			"Full - Run all tests",
		}
	case MenuConfigEdit:
		return []string{"Run with current settings", "Change file size", "Back"}
	case MenuFileSizeSelect:
		return []string{
			"64 MB (Quick test)",
			"128 MB",
			"256 MB (Default)",
			"512 MB",
			"1 GB",
			"2 GB",
			"4 GB (Full test)",
		}
	case MenuResults:
		return []string{"Save Results", "Run Another Test", "Exit"}
	default:
		return []string{}
	}
}
