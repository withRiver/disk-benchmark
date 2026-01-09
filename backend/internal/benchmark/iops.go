package benchmark

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"time"

	"disk-benchmark/internal/models"
	"disk-benchmark/internal/websocket"
	"disk-benchmark/pkg/directio"
)

// IOPSBenchmark performs random I/O operations per second tests.
type IOPSBenchmark struct {
	config   models.TestConfig
	hub      *websocket.Hub
	taskID   string
	warnings []string
}

// NewIOPSBenchmark creates a new IOPS benchmark.
func NewIOPSBenchmark(config models.TestConfig, hub *websocket.Hub, taskID string) *IOPSBenchmark {
	return &IOPSBenchmark{
		config:   config,
		hub:      hub,
		taskID:   taskID,
		warnings: make([]string, 0),
	}
}

// Run executes the IOPS benchmark.
func (b *IOPSBenchmark) Run(ctx context.Context) (*models.IOPSResult, error) {
	result := &models.IOPSResult{}

	// Create test file for random I/O
	testFile := fmt.Sprintf("%s/.disk-benchmark-iops-%s", b.config.DiskPath, b.taskID)
	if err := b.createTestFile(testFile); err != nil {
		return nil, fmt.Errorf("failed to create test file: %w", err)
	}
	defer os.Remove(testFile)

	// Clear cache
	ClearCache()

	// Run random read test
	b.sendProgress("Running random read IOPS test", 10)
	readResult, err := b.runRandomRead(ctx, testFile)
	if err != nil {
		return nil, fmt.Errorf("random read failed: %w", err)
	}
	result.RandomRead = *readResult

	// Clear cache
	ClearCache()

	// Run random write test
	b.sendProgress("Running random write IOPS test", 50)
	writeResult, err := b.runRandomWrite(ctx, testFile)
	if err != nil {
		return nil, fmt.Errorf("random write failed: %w", err)
	}
	result.RandomWrite = *writeResult

	b.sendProgress("IOPS test complete", 100)
	return result, nil
}

// runRandomRead performs random read IOPS test.
func (b *IOPSBenchmark) runRandomRead(ctx context.Context, testFile string) (*models.IOPSMetric, error) {
	file, useDirectIO, err := directio.OpenFileWithFallback(testFile, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("IOPS 读取测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	blockSize := 4096 // 4KB for IOPS tests
	buf := directio.AlignedBlock(blockSize)
	
	// Get file size for random offset calculation
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}
	fileSize := stat.Size()
	maxOffset := fileSize - int64(blockSize)
	if maxOffset < 0 {
		maxOffset = 0
	}

	// Number of blocks that can fit
	numBlocks := maxOffset / int64(blockSize)
	if numBlocks == 0 {
		numBlocks = 1
	}

	// Run for fixed duration (10 seconds)
	testDuration := 10 * time.Second
	ioCount := int64(0)

	start := time.Now()
	for time.Since(start) < testDuration {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Random offset aligned to block size
		blockNum := rand.Int63n(numBlocks)
		offset := blockNum * int64(blockSize)

		if _, err := file.Seek(offset, 0); err != nil {
			return nil, err
		}

		if _, err := file.Read(buf); err != nil {
			// EOF is expected at file end
			continue
		}

		ioCount++

		// Send metrics periodically
		if ioCount%1000 == 0 {
			elapsed := time.Since(start).Seconds()
			currentIOPS := float64(ioCount) / elapsed
			b.sendMetrics(currentIOPS, ioCount*int64(blockSize), elapsed)
		}
	}

	duration := time.Since(start)
	iops := float64(ioCount) / duration.Seconds()

	return &models.IOPSMetric{
		IOPS:      iops,
		BlockSize: blockSize,
		Duration:  duration.Seconds(),
	}, nil
}

// runRandomWrite performs random write IOPS test.
func (b *IOPSBenchmark) runRandomWrite(ctx context.Context, testFile string) (*models.IOPSMetric, error) {
	file, useDirectIO, err := directio.OpenFileWithFallback(testFile, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("IOPS 写入测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	blockSize := 4096 // 4KB for IOPS tests
	buf := directio.AlignedBlock(blockSize)
	for i := range buf {
		buf[i] = byte(rand.Intn(256))
	}

	// Get file size for random offset calculation
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}
	fileSize := stat.Size()
	maxOffset := fileSize - int64(blockSize)
	if maxOffset < 0 {
		maxOffset = 0
	}

	numBlocks := maxOffset / int64(blockSize)
	if numBlocks == 0 {
		numBlocks = 1
	}

	// Run for fixed duration (10 seconds)
	testDuration := 10 * time.Second
	ioCount := int64(0)

	start := time.Now()
	for time.Since(start) < testDuration {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Random offset aligned to block size
		blockNum := rand.Int63n(numBlocks)
		offset := blockNum * int64(blockSize)

		if _, err := file.Seek(offset, 0); err != nil {
			return nil, err
		}

		if _, err := file.Write(buf); err != nil {
			return nil, err
		}

		ioCount++

		// Sync periodically to ensure writes are committed
		if ioCount%100 == 0 {
			file.Sync()
		}

		// Send metrics periodically
		if ioCount%1000 == 0 {
			elapsed := time.Since(start).Seconds()
			currentIOPS := float64(ioCount) / elapsed
			b.sendMetrics(currentIOPS, ioCount*int64(blockSize), elapsed)
		}
	}

	file.Sync()
	duration := time.Since(start)
	iops := float64(ioCount) / duration.Seconds()

	return &models.IOPSMetric{
		IOPS:      iops,
		BlockSize: blockSize,
		Duration:  duration.Seconds(),
	}, nil
}

// createTestFile creates a test file for IOPS testing.
func (b *IOPSBenchmark) createTestFile(path string) error {
	file, _, err := directio.OpenFileWithFallback(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	blockSize := 1024 * 1024 // 1MB blocks for file creation
	buf := directio.AlignedBlock(blockSize)
	for i := range buf {
		buf[i] = byte(rand.Intn(256))
	}

	// Create 1GB test file for IOPS tests
	testSize := int64(1024 * 1024 * 1024)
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

func (b *IOPSBenchmark) sendProgress(message string, percent float64) {
	if b.hub != nil {
		b.hub.SendProgress(b.taskID, websocket.ProgressPayload{
			Phase:           "IOPS Test",
			PercentComplete: percent,
			Message:         message,
		})
	}
}

func (b *IOPSBenchmark) sendMetrics(iops float64, bytesProcessed int64, elapsed float64) {
	if b.hub != nil {
		b.hub.SendMetrics(b.taskID, websocket.MetricsPayload{
			Timestamp:      time.Now(),
			CurrentIOPS:    iops,
			BytesProcessed: bytesProcessed,
			ElapsedSeconds: elapsed,
		})
	}
}

// addWarning adds a warning message (deduplicates).
func (b *IOPSBenchmark) addWarning(msg string) {
	for _, w := range b.warnings {
		if w == msg {
			return
		}
	}
	b.warnings = append(b.warnings, msg)
}

// GetWarnings returns collected warnings.
func (b *IOPSBenchmark) GetWarnings() []string {
	return b.warnings
}
