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

// MemoryBenchmark performs memory vs disk comparison tests.
type MemoryBenchmark struct {
	config   models.TestConfig
	hub      *websocket.Hub
	taskID   string
	warnings []string
}

// NewMemoryBenchmark creates a new memory benchmark.
func NewMemoryBenchmark(config models.TestConfig, hub *websocket.Hub, taskID string) *MemoryBenchmark {
	return &MemoryBenchmark{
		config:   config,
		hub:      hub,
		taskID:   taskID,
		warnings: make([]string, 0),
	}
}

// Run executes the memory comparison benchmark.
func (b *MemoryBenchmark) Run(ctx context.Context) (*models.MemoryResult, error) {
	result := &models.MemoryResult{}

	// Measure memory bandwidth
	b.sendProgress("Measuring memory bandwidth", 10)
	memBandwidth, err := b.measureMemoryBandwidth(ctx)
	if err != nil {
		return nil, fmt.Errorf("memory bandwidth measurement failed: %w", err)
	}
	result.ReadMBps = memBandwidth
	result.CopyMBps = memBandwidth

	// Measure disk bandwidth
	b.sendProgress("Measuring disk bandwidth", 50)
	diskBandwidth, err := b.measureDiskBandwidth(ctx)
	if err != nil {
		return nil, fmt.Errorf("disk bandwidth measurement failed: %w", err)
	}
	result.WriteMBps = diskBandwidth

	// Calculate ratio
	if diskBandwidth > 0 {
		result.DiskReadRatio = memBandwidth / diskBandwidth
		result.DiskWriteRatio = memBandwidth / diskBandwidth
	}

	b.sendProgress("Memory compare test complete", 100)
	return result, nil
}

// measureMemoryBandwidth measures memory read/write bandwidth.
func (b *MemoryBenchmark) measureMemoryBandwidth(ctx context.Context) (float64, error) {
	// Use 256MB buffer for memory test
	bufferSize := 256 * 1024 * 1024
	iterations := 10

	// Allocate source and destination buffers
	src := make([]byte, bufferSize)
	dst := make([]byte, bufferSize)

	// Initialize source with pattern
	for i := range src {
		src[i] = byte(i % 256)
	}

	var totalBandwidth float64

	for iter := 0; iter < iterations; iter++ {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}

		// Measure memory copy bandwidth
		start := time.Now()
		copy(dst, src)
		duration := time.Since(start)

		// Calculate bandwidth in MB/s
		bandwidth := float64(bufferSize) / (1024 * 1024) / duration.Seconds()
		totalBandwidth += bandwidth
	}

	return totalBandwidth / float64(iterations), nil
}

// measureDiskBandwidth measures disk read bandwidth for comparison.
func (b *MemoryBenchmark) measureDiskBandwidth(ctx context.Context) (float64, error) {
	testFile := fmt.Sprintf("%s/.disk-benchmark-memcmp-%s", b.config.DiskPath, b.taskID)

	// Create test file
	if err := b.createTestFile(testFile); err != nil {
		return 0, err
	}
	defer os.Remove(testFile)

	// Clear cache
	ClearCache()

	// Measure read bandwidth
	file, useDirectIO, err := directio.OpenFileWithFallback(testFile, os.O_RDONLY, 0)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("内存对比测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	blockSize := 1024 * 1024 // 1MB
	buf := directio.AlignedBlock(blockSize)
	testSize := int64(256 * 1024 * 1024) // 256MB

	var totalBandwidth float64
	iterations := 3

	for iter := 0; iter < iterations; iter++ {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}

		// Seek to beginning
		if _, err := file.Seek(0, 0); err != nil {
			return 0, err
		}

		// Clear cache before each iteration
		ClearCache()

		bytesRead := int64(0)
		start := time.Now()

		for bytesRead < testSize {
			n, err := file.Read(buf)
			if err != nil {
				break
			}
			bytesRead += int64(n)
		}

		duration := time.Since(start)
		bandwidth := float64(bytesRead) / (1024 * 1024) / duration.Seconds()
		totalBandwidth += bandwidth
	}

	return totalBandwidth / float64(iterations), nil
}

// createTestFile creates a test file for disk bandwidth measurement.
func (b *MemoryBenchmark) createTestFile(path string) error {
	file, _, err := directio.OpenFileWithFallback(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	blockSize := 1024 * 1024 // 1MB
	buf := directio.AlignedBlock(blockSize)
	for i := range buf {
		buf[i] = byte(i % 256)
	}

	testSize := int64(256 * 1024 * 1024) // 256MB
	written := int64(0)

	for written < testSize {
		n, err := file.Write(buf)
		if err != nil {
			return err
		}
		written += int64(n)
	}

	return file.Sync()
}

func (b *MemoryBenchmark) sendProgress(message string, percent float64) {
	if b.hub != nil {
		b.hub.SendProgress(b.taskID, websocket.ProgressPayload{
			Phase:           "Memory Compare Test",
			PercentComplete: percent,
			Message:         message,
		})
	}
}

// addWarning adds a warning message (deduplicates).
func (b *MemoryBenchmark) addWarning(msg string) {
	for _, w := range b.warnings {
		if w == msg {
			return
		}
	}
	b.warnings = append(b.warnings, msg)
}

// GetWarnings returns collected warnings.
func (b *MemoryBenchmark) GetWarnings() []string {
	return b.warnings
}
