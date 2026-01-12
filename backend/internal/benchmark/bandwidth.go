// Package benchmark provides disk benchmark functionality.
package benchmark

import (
	"context"
	"fmt"
	"os"
	"time"

	"disk-benchmark/internal/models"
	"disk-benchmark/internal/websocket"
	"disk-benchmark/pkg/directio"
)

// BandwidthBenchmark performs sequential read/write bandwidth tests.
type BandwidthBenchmark struct {
	config   models.TestConfig
	hub      *websocket.Hub
	taskID   string
	warnings []string
}

// NewBandwidthBenchmark creates a new bandwidth benchmark.
func NewBandwidthBenchmark(config models.TestConfig, hub *websocket.Hub, taskID string) *BandwidthBenchmark {
	return &BandwidthBenchmark{
		config:   config,
		hub:      hub,
		taskID:   taskID,
		warnings: make([]string, 0),
	}
}

// Run executes the bandwidth benchmark.
func (b *BandwidthBenchmark) Run(ctx context.Context) (*models.BandwidthResult, error) {
	result := &models.BandwidthResult{}

	// Clear cache before tests
	if err := ClearCache(); err != nil {
		// Log warning but continue - may not have root privileges
		// Don't print to stdout as it interferes with TUI
		_ = err
	}

	// Run sequential read test
	b.sendProgress("Running sequential read test", 10)
	readResult, err := b.runSequentialRead(ctx)
	if err != nil {
		return nil, fmt.Errorf("sequential read failed: %w", err)
	}
	result.SequentialRead = *readResult

	// Clear cache between tests
	ClearCache()

	// Run sequential write test
	b.sendProgress("Running sequential write test", 50)
	writeResult, err := b.runSequentialWrite(ctx)
	if err != nil {
		return nil, fmt.Errorf("sequential write failed: %w", err)
	}
	result.SequentialWrite = *writeResult

	b.sendProgress("Bandwidth test complete", 100)
	return result, nil
}

// runSequentialRead performs sequential read benchmark with averaging.
func (b *BandwidthBenchmark) runSequentialRead(ctx context.Context) (*models.BandwidthMetric, error) {
	testFile := fmt.Sprintf("%s/.disk-benchmark-test-%s", b.config.DiskPath, b.taskID)
	
	// Create test file first
	if err := b.createTestFile(testFile); err != nil {
		return nil, fmt.Errorf("failed to create test file: %w", err)
	}
	defer os.Remove(testFile)

	var totalBandwidth float64
	var totalDuration time.Duration

	for i := 0; i < b.config.Iterations; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Clear cache before each iteration
		ClearCache()

		bandwidth, duration, err := b.measureRead(testFile)
		if err != nil {
			return nil, err
		}

		totalBandwidth += bandwidth
		totalDuration += duration

		b.sendMetrics(bandwidth, int64(i+1)*b.config.FileSize, duration.Seconds())
	}

	avgBandwidth := totalBandwidth / float64(b.config.Iterations)
	avgDuration := totalDuration / time.Duration(b.config.Iterations)

	return &models.BandwidthMetric{
		BandwidthMBps: avgBandwidth,
		BlockSize:     b.config.BlockSize,
		FileSize:      b.config.FileSize,
		Duration:      avgDuration.Seconds(),
	}, nil
}

// runSequentialWrite performs sequential write benchmark with averaging.
func (b *BandwidthBenchmark) runSequentialWrite(ctx context.Context) (*models.BandwidthMetric, error) {
	var totalBandwidth float64
	var totalDuration time.Duration

	for i := 0; i < b.config.Iterations; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		testFile := fmt.Sprintf("%s/.disk-benchmark-write-%s-%d", b.config.DiskPath, b.taskID, i)
		
		// Clear cache before each iteration
		ClearCache()

		bandwidth, duration, err := b.measureWrite(testFile)
		os.Remove(testFile) // Clean up after each iteration
		
		if err != nil {
			return nil, err
		}

		totalBandwidth += bandwidth
		totalDuration += duration

		b.sendMetrics(bandwidth, int64(i+1)*b.config.FileSize, duration.Seconds())
	}

	avgBandwidth := totalBandwidth / float64(b.config.Iterations)
	avgDuration := totalDuration / time.Duration(b.config.Iterations)

	return &models.BandwidthMetric{
		BandwidthMBps: avgBandwidth,
		BlockSize:     b.config.BlockSize,
		FileSize:      b.config.FileSize,
		Duration:      avgDuration.Seconds(),
	}, nil
}

// createTestFile creates a test file for reading.
func (b *BandwidthBenchmark) createTestFile(path string) error {
	file, useDirectIO, err := directio.OpenFileWithFallback(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("Direct I/O 不可用，已回退到普通 I/O 模式。测试结果可能受系统缓存影响。")
	}

	buf := directio.AlignedBlock(b.config.BlockSize)
	// Fill with pattern
	for i := range buf {
		buf[i] = byte(i % 256)
	}

	written := int64(0)
	for written < b.config.FileSize {
		n, err := file.Write(buf)
		if err != nil {
			return err
		}
		written += int64(n)
	}

	// Sync to disk
	return file.Sync()
}

// measureRead measures read bandwidth.
func (b *BandwidthBenchmark) measureRead(path string) (float64, time.Duration, error) {
	file, useDirectIO, err := directio.OpenFileWithFallback(path, os.O_RDONLY, 0)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("读取测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	buf := directio.AlignedBlock(b.config.BlockSize)
	bytesRead := int64(0)

	start := time.Now()
	for bytesRead < b.config.FileSize {
		n, err := file.Read(buf)
		if err != nil {
			break
		}
		bytesRead += int64(n)
	}
	duration := time.Since(start)

	// Calculate bandwidth in MB/s
	bandwidthMBps := float64(bytesRead) / (1024 * 1024) / duration.Seconds()

	return bandwidthMBps, duration, nil
}

// measureWrite measures write bandwidth.
func (b *BandwidthBenchmark) measureWrite(path string) (float64, time.Duration, error) {
	file, useDirectIO, err := directio.OpenFileWithFallback(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("写入测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	buf := directio.AlignedBlock(b.config.BlockSize)
	// Fill with pattern
	for i := range buf {
		buf[i] = byte(i % 256)
	}

	written := int64(0)

	start := time.Now()
	for written < b.config.FileSize {
		n, err := file.Write(buf)
		if err != nil {
			return 0, 0, err
		}
		written += int64(n)
	}
	// Sync to ensure all data is written
	file.Sync()
	duration := time.Since(start)

	// Calculate bandwidth in MB/s
	bandwidthMBps := float64(written) / (1024 * 1024) / duration.Seconds()

	return bandwidthMBps, duration, nil
}

func (b *BandwidthBenchmark) sendProgress(message string, percent float64) {
	if b.hub != nil {
		b.hub.SendProgress(b.taskID, websocket.ProgressPayload{
			Phase:           "Bandwidth Test",
			PercentComplete: percent,
			Message:         message,
		})
	}
}

func (b *BandwidthBenchmark) sendMetrics(bandwidth float64, bytesProcessed int64, elapsed float64) {
	if b.hub != nil {
		b.hub.SendMetrics(b.taskID, websocket.MetricsPayload{
			Timestamp:        time.Now(),
			CurrentBandwidth: bandwidth,
			BytesProcessed:   bytesProcessed,
			ElapsedSeconds:   elapsed,
		})
	}
}

// addWarning adds a warning message (deduplicates).
func (b *BandwidthBenchmark) addWarning(msg string) {
	for _, w := range b.warnings {
		if w == msg {
			return
		}
	}
	b.warnings = append(b.warnings, msg)
}

// GetWarnings returns collected warnings.
func (b *BandwidthBenchmark) GetWarnings() []string {
	return b.warnings
}
