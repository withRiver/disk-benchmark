package cli

import (
	"context"
	"fmt"
	"log"
	"time"

	"disk-benchmark/internal/benchmark"
	"disk-benchmark/internal/models"
)

// Runner executes benchmark tests for the CLI.
type Runner struct {
	config   models.TestConfig
	progress ProgressReporter
	noColor  bool
}

// NewRunner creates a new benchmark runner.
func NewRunner(config models.TestConfig, progress ProgressReporter, noColor bool) *Runner {
	return &Runner{
		config:   config,
		progress: progress,
		noColor:  noColor,
	}
}

// RunTest executes a benchmark test of the specified type.
func (r *Runner) RunTest(ctx context.Context, testType string) (*models.BenchmarkResult, error) {
	// Validate config
	if err := r.config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Collect system info
	sysInfo, err := benchmark.CollectSystemInfo(r.config.DiskPath)
	if err != nil {
		log.Printf("Warning: failed to collect system info: %v", err)
	}

	// Initialize result
	result := &models.BenchmarkResult{
		TaskID:      fmt.Sprintf("cli-%d", time.Now().UnixNano()),
		SystemInfo:  sysInfo,
		GeneratedAt: time.Now(),
	}

	// Execute based on test type (pass nil for hub - benchmark code handles nil safely)
	switch testType {
	case "bandwidth":
		r.progress.Start("Bandwidth Test", 100)
		bm := benchmark.NewBandwidthBenchmark(r.config, nil, result.TaskID)
		bandwidthResult, err := bm.Run(ctx)
		if err != nil {
			return nil, fmt.Errorf("bandwidth test failed: %w", err)
		}
		result.Bandwidth = bandwidthResult
		result.Warnings = append(result.Warnings, bm.GetWarnings()...)

	case "blocksize":
		r.progress.Start("Block Size Test", 100)
		bm := benchmark.NewBlockSizeBenchmark(r.config, nil, result.TaskID)
		blockSizeResult, err := bm.Run(ctx)
		if err != nil {
			return nil, fmt.Errorf("block size test failed: %w", err)
		}
		result.BlockSize = blockSizeResult
		result.Warnings = append(result.Warnings, bm.GetWarnings()...)

	case "iops":
		r.progress.Start("IOPS Test", 100)
		bm := benchmark.NewIOPSBenchmark(r.config, nil, result.TaskID)
		iopsResult, err := bm.Run(ctx)
		if err != nil {
			return nil, fmt.Errorf("IOPS test failed: %w", err)
		}
		result.IOPS = iopsResult
		result.Warnings = append(result.Warnings, bm.GetWarnings()...)

	case "latency":
		r.progress.Start("Latency Test", 100)
		bm := benchmark.NewLatencyBenchmark(r.config, nil, result.TaskID)
		latencyResult, err := bm.Run(ctx)
		if err != nil {
			return nil, fmt.Errorf("latency test failed: %w", err)
		}
		result.Latency = latencyResult
		result.Warnings = append(result.Warnings, bm.GetWarnings()...)

	case "memory", "memory_compare":
		r.progress.Start("Memory Compare Test", 100)
		bm := benchmark.NewMemoryBenchmark(r.config, nil, result.TaskID)
		memoryResult, err := bm.Run(ctx)
		if err != nil {
			return nil, fmt.Errorf("memory compare test failed: %w", err)
		}
		result.Memory = memoryResult
		result.Warnings = append(result.Warnings, bm.GetWarnings()...)

	case "full":
		if err := r.runFullTest(ctx, result); err != nil {
			return nil, err
		}

	default:
		return nil, fmt.Errorf("unknown test type: %s", testType)
	}

	r.progress.Complete("Test completed")
	return result, nil
}

// runFullTest executes all benchmark tests.
func (r *Runner) runFullTest(ctx context.Context, result *models.BenchmarkResult) error {
	r.progress.Start("Full Test Suite", 5)

	// Check context cancellation helper
	checkCancelled := func() bool {
		select {
		case <-ctx.Done():
			return true
		default:
			return false
		}
	}

	// Bandwidth
	r.progress.Update(1, "Running bandwidth test...", "")
	bm := benchmark.NewBandwidthBenchmark(r.config, nil, result.TaskID)
	bandwidthResult, err := bm.Run(ctx)
	if err != nil {
		if checkCancelled() {
			return ctx.Err()
		}
		return fmt.Errorf("bandwidth test failed: %w", err)
	}
	result.Bandwidth = bandwidthResult
	result.Warnings = append(result.Warnings, bm.GetWarnings()...)

	if checkCancelled() {
		return ctx.Err()
	}

	// Block size
	r.progress.Update(2, "Running block size test...", "")
	bs := benchmark.NewBlockSizeBenchmark(r.config, nil, result.TaskID)
	blockSizeResult, err := bs.Run(ctx)
	if err != nil {
		if checkCancelled() {
			return ctx.Err()
		}
		return fmt.Errorf("block size test failed: %w", err)
	}
	result.BlockSize = blockSizeResult
	result.Warnings = append(result.Warnings, bs.GetWarnings()...)

	if checkCancelled() {
		return ctx.Err()
	}

	// IOPS
	r.progress.Update(3, "Running IOPS test...", "")
	iops := benchmark.NewIOPSBenchmark(r.config, nil, result.TaskID)
	iopsResult, err := iops.Run(ctx)
	if err != nil {
		if checkCancelled() {
			return ctx.Err()
		}
		return fmt.Errorf("IOPS test failed: %w", err)
	}
	result.IOPS = iopsResult
	result.Warnings = append(result.Warnings, iops.GetWarnings()...)

	if checkCancelled() {
		return ctx.Err()
	}

	// Latency
	r.progress.Update(4, "Running latency test...", "")
	lat := benchmark.NewLatencyBenchmark(r.config, nil, result.TaskID)
	latencyResult, err := lat.Run(ctx)
	if err != nil {
		if checkCancelled() {
			return ctx.Err()
		}
		return fmt.Errorf("latency test failed: %w", err)
	}
	result.Latency = latencyResult
	result.Warnings = append(result.Warnings, lat.GetWarnings()...)

	if checkCancelled() {
		return ctx.Err()
	}

	// Memory
	r.progress.Update(5, "Running memory compare test...", "")
	mem := benchmark.NewMemoryBenchmark(r.config, nil, result.TaskID)
	memoryResult, err := mem.Run(ctx)
	if err != nil {
		if checkCancelled() {
			return ctx.Err()
		}
		return fmt.Errorf("memory compare test failed: %w", err)
	}
	result.Memory = memoryResult
	result.Warnings = append(result.Warnings, mem.GetWarnings()...)

	return nil
}

// Cleanup cleans up temporary test files.
func (r *Runner) Cleanup(taskID string) error {
	if r.config.DiskPath == "" {
		return nil
	}
	return benchmark.CleanupTaskFiles(r.config.DiskPath, taskID)
}
