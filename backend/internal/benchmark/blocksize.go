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

// BlockSizes defines the block sizes to test (optimized for faster testing).
var BlockSizes = []int{
	4 * 1024,        // 4KB
	16 * 1024,       // 16KB
	64 * 1024,       // 64KB
	256 * 1024,      // 256KB
	1024 * 1024,     // 1MB
	4 * 1024 * 1024, // 4MB
	16 * 1024 * 1024, // 16MB
}

// BlockSizeBenchmark performs block size optimization tests.
type BlockSizeBenchmark struct {
	config   models.TestConfig
	hub      *websocket.Hub
	taskID   string
	warnings []string
}

// NewBlockSizeBenchmark creates a new block size benchmark.
func NewBlockSizeBenchmark(config models.TestConfig, hub *websocket.Hub, taskID string) *BlockSizeBenchmark {
	return &BlockSizeBenchmark{
		config:   config,
		hub:      hub,
		taskID:   taskID,
		warnings: make([]string, 0),
	}
}

// Run executes the block size benchmark.
func (b *BlockSizeBenchmark) Run(ctx context.Context) (*models.BlockSizeResult, error) {
	result := &models.BlockSizeResult{
		Results: make([]models.BlockSizeMetric, 0, len(BlockSizes)),
	}

	totalSteps := len(BlockSizes) * 2 // Read and write for each size
	currentStep := 0

	var maxReadBandwidth, maxWriteBandwidth float64

	// Send progress message instead of printing to stdout
	b.sendProgress(fmt.Sprintf("Testing %d block sizes", len(BlockSizes)), 0)

	for _, blockSize := range BlockSizes {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		metric := models.BlockSizeMetric{
			BlockSize: blockSize,
		}

		// Test read bandwidth
		b.sendProgress(fmt.Sprintf("Testing read with %dKB blocks", blockSize/1024), float64(currentStep)/float64(totalSteps)*100)
		readBandwidth, err := b.testReadBandwidth(ctx, blockSize)
		if err != nil {
			return nil, fmt.Errorf("read test failed for %dKB: %w", blockSize/1024, err)
		}
		metric.ReadBandwidthMBps = readBandwidth
		metric.ReadMBps = readBandwidth
		// Calculate IOPS: (bandwidth in MB/s * 1024 * 1024) / block size
		metric.ReadIOPS = (readBandwidth * 1024 * 1024) / float64(blockSize)
		currentStep++

		// Test write bandwidth
		b.sendProgress(fmt.Sprintf("Testing write with %dKB blocks", blockSize/1024), float64(currentStep)/float64(totalSteps)*100)
		writeBandwidth, err := b.testWriteBandwidth(ctx, blockSize)
		if err != nil {
			return nil, fmt.Errorf("write test failed for %dKB: %w", blockSize/1024, err)
		}
		metric.WriteBandwidthMBps = writeBandwidth
		metric.WriteMBps = writeBandwidth
		// Calculate IOPS: (bandwidth in MB/s * 1024 * 1024) / block size
		metric.WriteIOPS = (writeBandwidth * 1024 * 1024) / float64(blockSize)
		currentStep++

		result.Results = append(result.Results, metric)

		// Track optimal block sizes separately for read and write
		if readBandwidth > maxReadBandwidth {
			maxReadBandwidth = readBandwidth
			result.OptimalReadBlock = blockSize
		}
		if writeBandwidth > maxWriteBandwidth {
			maxWriteBandwidth = writeBandwidth
			result.OptimalWriteBlock = blockSize
		}

		b.sendMetrics(readBandwidth, writeBandwidth, blockSize)
	}

	// Set optimal block size to the one with best combined performance
	if result.OptimalReadBlock > 0 {
		result.OptimalBlockSize = result.OptimalReadBlock
	}
	result.OptimalReadBandwidth = maxReadBandwidth
	result.OptimalWriteBandwidth = maxWriteBandwidth

	b.sendProgress("Block size test complete", 100)
	return result, nil
}

// testReadBandwidth tests read bandwidth with a specific block size.
func (b *BlockSizeBenchmark) testReadBandwidth(ctx context.Context, blockSize int) (float64, error) {
	testFile := fmt.Sprintf("%s/.disk-benchmark-blocksize-%s", b.config.DiskPath, b.taskID)
	
	// Create test file
	if err := b.createTestFile(testFile, blockSize); err != nil {
		return 0, err
	}
	defer os.Remove(testFile)

	// Clear cache
	ClearCache()

	// Measure read
	file, useDirectIO, err := directio.OpenFileWithFallback(testFile, os.O_RDONLY, 0)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("块大小测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	buf := directio.AlignedBlock(blockSize)
	bytesRead := int64(0)
	testSize := b.config.FileSize / 8 // Use even smaller size for block size tests

	start := time.Now()
	for bytesRead < testSize {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}

		n, err := file.Read(buf)
		if err != nil {
			break
		}
		bytesRead += int64(n)
	}
	duration := time.Since(start)

	return float64(bytesRead) / (1024 * 1024) / duration.Seconds(), nil
}

// testWriteBandwidth tests write bandwidth with a specific block size.
func (b *BlockSizeBenchmark) testWriteBandwidth(ctx context.Context, blockSize int) (float64, error) {
	testFile := fmt.Sprintf("%s/.disk-benchmark-blocksize-write-%s", b.config.DiskPath, b.taskID)
	defer os.Remove(testFile)

	// Clear cache
	ClearCache()

	file, useDirectIO, err := directio.OpenFileWithFallback(testFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("块大小写入测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	buf := directio.AlignedBlock(blockSize)
	for i := range buf {
		buf[i] = byte(i % 256)
	}

	written := int64(0)
	testSize := b.config.FileSize / 8 // Use even smaller size for block size tests

	start := time.Now()
	for written < testSize {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}

		n, err := file.Write(buf)
		if err != nil {
			return 0, err
		}
		written += int64(n)
	}
	file.Sync()
	duration := time.Since(start)

	return float64(written) / (1024 * 1024) / duration.Seconds(), nil
}

// createTestFile creates a test file with the specified block size.
func (b *BlockSizeBenchmark) createTestFile(path string, blockSize int) error {
	file, _, err := directio.OpenFileWithFallback(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	buf := directio.AlignedBlock(blockSize)
	for i := range buf {
		buf[i] = byte(i % 256)
	}

	written := int64(0)
	testSize := b.config.FileSize / 8

	for written < testSize {
		n, err := file.Write(buf)
		if err != nil {
			return err
		}
		written += int64(n)
	}

	return file.Sync()
}

func (b *BlockSizeBenchmark) sendProgress(message string, percent float64) {
	if b.hub != nil {
		b.hub.SendProgress(b.taskID, websocket.ProgressPayload{
			Phase:           "Block Size Test",
			PercentComplete: percent,
			Message:         message,
		})
	}
}

func (b *BlockSizeBenchmark) sendMetrics(readBandwidth, writeBandwidth float64, blockSize int) {
	if b.hub != nil {
		b.hub.SendMetrics(b.taskID, websocket.MetricsPayload{
			Timestamp:        time.Now(),
			CurrentBandwidth: (readBandwidth + writeBandwidth) / 2,
			BytesProcessed:   int64(blockSize),
			ElapsedSeconds:   0,
		})
	}
}

// addWarning adds a warning message (deduplicates).
func (b *BlockSizeBenchmark) addWarning(msg string) {
	for _, w := range b.warnings {
		if w == msg {
			return
		}
	}
	b.warnings = append(b.warnings, msg)
}

// GetWarnings returns collected warnings.
func (b *BlockSizeBenchmark) GetWarnings() []string {
	return b.warnings
}
