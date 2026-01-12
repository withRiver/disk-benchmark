package cli

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"disk-benchmark/internal/benchmark"
	"disk-benchmark/internal/models"

	"github.com/spf13/cobra"
)

// Global flags
var (
	cfgFile   string
	noColor   bool
	logFile   string
	quiet     bool
)

// NewRootCommand creates the root cobra command.
func NewRootCommand(app *App) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "disk-benchmark",
		Short: "Disk performance benchmark tool",
		Long: `A comprehensive disk performance benchmark tool for Linux.
Supports both interactive menu mode and command-line arguments mode.

Run without arguments to enter interactive mode, or use commands for automation.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Default: run interactive mode
			return runInteractiveMode(app)
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	// Global flags
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default: ~/.disk-benchmark/config.yaml)")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable colored output")
	rootCmd.PersistentFlags().StringVar(&logFile, "log", "", "enable logging to specified file")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-essential output")

	// Add subcommands
	rootCmd.AddCommand(newRunCommand(app))
	rootCmd.AddCommand(newListCommand())
	rootCmd.AddCommand(newCleanCommand(app))
	rootCmd.AddCommand(newVersionCommand(app))
	rootCmd.AddCommand(newConfigCommand(app))

	return rootCmd
}

// newRunCommand creates the run subcommand.
func newRunCommand(app *App) *cobra.Command {
	var (
		path       string
		testType   string
		format     string
		output     string
		fileSize   string
		iterations int
		blockSize  string
	)

	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run benchmark tests",
		Long:  `Execute disk benchmark tests with specified parameters.`,
		Example: `  disk-benchmark run --path /data --test bandwidth
  disk-benchmark run -p /data -t full -f json -o results.json
  disk-benchmark run -p /tmp -t iops --file-size 1GB --iterations 5`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runBenchmark(app, path, testType, format, output, fileSize, iterations, blockSize)
		},
	}

	cmd.Flags().StringVarP(&path, "path", "p", "", "target directory path to test (required)")
	cmd.Flags().StringVarP(&testType, "test", "t", "full", "test type: bandwidth, blocksize, iops, latency, memory, full")
	cmd.Flags().StringVarP(&format, "format", "f", "table", "output format: table, json, csv")
	cmd.Flags().StringVarP(&output, "output", "o", "", "save results to file")
	cmd.Flags().StringVar(&fileSize, "file-size", "4GB", "test file size (e.g., 1GB, 512MB)")
	cmd.Flags().IntVarP(&iterations, "iterations", "i", 3, "number of test iterations")
	cmd.Flags().StringVarP(&blockSize, "block-size", "b", "1MB", "block size for single tests")

	cmd.MarkFlagRequired("path")

	return cmd
}

// runBenchmark executes the benchmark with the given parameters.
func runBenchmark(app *App, path, testType, format, output, fileSize string, iterations int, blockSize string) error {
	// Validate arguments
	exitCode, err := ValidateArgs(path, testType, format, output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		ExitWithCode(exitCode)
		return err
	}

	// Parse file size
	fileSizeBytes, err := ParseFileSize(fileSize)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid file size: %v\n", err)
		ExitWithCode(ExitInvalidArgs)
		return err
	}

	// Parse block size
	blockSizeBytes, err := ParseBlockSize(blockSize)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid block size: %v\n", err)
		ExitWithCode(ExitInvalidArgs)
		return err
	}

	// Pre-flight check
	if err := PreFlightCheck(path, fileSizeBytes); err != nil {
		if strings.Contains(err.Error(), "insufficient disk space") {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			ExitWithCode(ExitInsufficientSpace)
			return err
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		ExitWithCode(ExitError)
		return err
	}

	// Create test config
	config := models.TestConfig{
		DiskPath:   path,
		FileSize:   fileSizeBytes,
		Iterations: iterations,
		BlockSize:  blockSizeBytes,
		BlockSizes: models.DefaultBlockSizes,
		QueueDepth: models.DefaultQueueDepth,
	}

	// Create progress reporter
	var progress ProgressReporter
	if quiet {
		progress = &NullProgress{}
	} else {
		tp := NewTerminalProgress(noColor || !ColorSupported())
		tp.RenderHint()
		progress = tp
	}

	// Create runner
	runner := NewRunner(config, progress, noColor)

	// Run benchmark
	result, err := runner.RunTest(app.Context(), testType)
	if err != nil {
		if app.Context().Err() != nil {
			fmt.Println("\nBenchmark cancelled. Cleaning up temporary files...")
			if result != nil {
				runner.Cleanup(result.TaskID)
			}
			ExitWithCode(ExitCancelled)
			return err
		}
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		ExitWithCode(ExitError)
		return err
	}

	// Format output
	outputFormat, _ := ParseOutputFormat(format)
	formatter := NewFormatter(outputFormat, noColor)
	outputStr, err := formatter.Format(result)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting output: %v\n", err)
		ExitWithCode(ExitError)
		return err
	}

	// Write output
	if err := WriteOutput(outputStr, output); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		ExitWithCode(ExitError)
		return err
	}

	if output != "" && !quiet {
		fmt.Printf("Results saved to: %s\n", output)
	}

	return nil
}

// newListCommand creates the list subcommand.
func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List available test types",
		Long:  `Display all available benchmark test types and their descriptions.`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Available Test Types:")
			fmt.Println("  bandwidth   - Sequential read/write bandwidth test")
			fmt.Println("  blocksize   - Optimal block size detection")
			fmt.Println("  iops        - Random I/O operations per second")
			fmt.Println("  latency     - I/O latency distribution analysis")
			fmt.Println("  memory      - Memory vs disk performance comparison")
			fmt.Println("  full        - Run all tests")
		},
	}
}

// newCleanCommand creates the clean subcommand.
func newCleanCommand(app *App) *cobra.Command {
	var (
		path   string
		dryRun bool
		force  bool
	)

	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Clean up test files",
		Long:  `Remove temporary test files from previous benchmark runs.`,
		Example: `  disk-benchmark clean -p /data --dry-run
  disk-benchmark clean -p /data -f`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runClean(path, dryRun, force)
		},
	}

	cmd.Flags().StringVarP(&path, "path", "p", "", "directory to clean (required)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be deleted")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "skip confirmation")

	cmd.MarkFlagRequired("path")

	return cmd
}

// runClean executes the clean command.
func runClean(path string, dryRun, force bool) error {
	if err := ValidatePath(path); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return err
	}

	if dryRun {
		fmt.Printf("Would clean test files from: %s\n", path)
		// List files that would be deleted
		files, err := benchmark.ListTestFiles(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error listing files: %v\n", err)
			return err
		}
		if len(files) == 0 {
			fmt.Println("No test files found.")
			return nil
		}
		for _, f := range files {
			fmt.Printf("  Would delete: %s\n", f)
		}
		return nil
	}

	if !force {
		fmt.Printf("This will delete all test files from: %s\n", path)
		fmt.Print("Continue? [y/N]: ")
		var response string
		fmt.Scanln(&response)
		if strings.ToLower(response) != "y" && strings.ToLower(response) != "yes" {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	if err := benchmark.CleanupAllTestFiles(path); err != nil {
		fmt.Fprintf(os.Stderr, "Error cleaning files: %v\n", err)
		return err
	}

	fmt.Println("Cleanup complete.")
	return nil
}

// newVersionCommand creates the version subcommand.
func newVersionCommand(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("disk-benchmark version %s\n", app.Version)
			fmt.Printf("Built: %s\n", app.BuildDate)
			fmt.Printf("Go version: %s\n", runtime.Version())
			fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
		},
	}
}

// newConfigCommand creates the config subcommand.
func newConfigCommand(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
		Long:  `Initialize, view, and modify configuration settings.`,
	}

	cmd.AddCommand(newConfigInitCommand())
	cmd.AddCommand(newConfigShowCommand())
	cmd.AddCommand(newConfigSetCommand())

	return cmd
}

// newConfigInitCommand creates the config init subcommand.
func newConfigInitCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize configuration file",
		RunE: func(cmd *cobra.Command, args []string) error {
			return initConfig(force)
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "overwrite existing config")

	return cmd
}

// newConfigShowCommand creates the config show subcommand.
func newConfigShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			return showConfig()
		},
	}
}

// newConfigSetCommand creates the config set subcommand.
func newConfigSetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Set a configuration value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return setConfigValue(args[0], args[1])
		},
	}
}

// runInteractiveMode starts the interactive TUI mode.
func runInteractiveMode(app *App) error {
	interactive := NewInteractiveMode(app, noColor || !ColorSupported())
	if err := interactive.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return err
	}
	return nil
}
