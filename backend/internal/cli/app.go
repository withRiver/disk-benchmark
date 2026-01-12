// Package cli provides the command-line interface for disk-benchmark.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// App represents the CLI application.
type App struct {
	Version   string
	BuildDate string
	GoVersion string

	ctx    context.Context
	cancel context.CancelFunc
}

// NewApp creates a new CLI application instance.
func NewApp(version, buildDate, goVersion string) *App {
	ctx, cancel := context.WithCancel(context.Background())
	return &App{
		Version:   version,
		BuildDate: buildDate,
		GoVersion: goVersion,
		ctx:       ctx,
		cancel:    cancel,
	}
}

// Run starts the CLI application.
func (a *App) Run() error {
	// Setup signal handling
	a.setupSignalHandler()

	// Execute root command
	return a.executeRootCommand()
}

// setupSignalHandler sets up graceful shutdown on Ctrl+C.
func (a *App) setupSignalHandler() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		fmt.Println("\nCancelling...")
		a.cancel()
	}()
}

// Context returns the application context.
func (a *App) Context() context.Context {
	return a.ctx
}

// Cancel cancels the application context.
func (a *App) Cancel() {
	a.cancel()
}

// executeRootCommand executes the cobra root command.
func (a *App) executeRootCommand() error {
	rootCmd := NewRootCommand(a)
	return rootCmd.Execute()
}

// Exit codes
const (
	ExitSuccess          = 0
	ExitError            = 1
	ExitInvalidArgs      = 2
	ExitPermissionDenied = 3
	ExitInsufficientSpace = 4
	ExitCancelled        = 130
)

// ExitWithCode exits the application with the given exit code.
func ExitWithCode(code int) {
	os.Exit(code)
}
