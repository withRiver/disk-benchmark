package benchmark

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"time"

	"disk-benchmark/internal/models"
	"disk-benchmark/internal/websocket"
	"disk-benchmark/pkg/directio"
)

// LatencyBenchmark performs I/O latency measurement tests.
type LatencyBenchmark struct {
	config   models.TestConfig
	hub      *websocket.Hub
	taskID   string
	warnings []string
}

// NewLatencyBenchmark creates a new latency benchmark.
func NewLatencyBenchmark(config models.TestConfig, hub *websocket.Hub, taskID string) *LatencyBenchmark {
	return &LatencyBenchmark{
		config:   config,
		hub:      hub,
		taskID:   taskID,
		warnings: make([]string, 0),
	}
}

// Run executes the latency benchmark.
func (b *LatencyBenchmark) Run(ctx context.Context) (*models.LatencyResult, error) {
	result := &models.LatencyResult{}

	// Create test file
	testFile := fmt.Sprintf("%s/.disk-benchmark-latency-%s", b.config.DiskPath, b.taskID)
	if err := b.createTestFile(testFile); err != nil {
		return nil, fmt.Errorf("failed to create test file: %w", err)
	}
	defer os.Remove(testFile)

	// Clear cache
	ClearCache()

	// Measure read latency
	b.sendProgress("Measuring read latency", 10)
	readLatencies, err := b.measureReadLatency(ctx, testFile)
	if err != nil {
		return nil, fmt.Errorf("read latency measurement failed: %w", err)
	}
	result.ReadLatency = b.calculateMetrics(readLatencies)

	// Clear cache
	ClearCache()

	// Measure write latency
	b.sendProgress("Measuring write latency", 50)
	writeLatencies, err := b.measureWriteLatency(ctx, testFile)
	if err != nil {
		return nil, fmt.Errorf("write latency measurement failed: %w", err)
	}
	result.WriteLatency = b.calculateMetrics(writeLatencies)

	b.sendProgress("Latency test complete", 100)
	return result, nil
}

// measureReadLatency measures individual read operation latencies.
func (b *LatencyBenchmark) measureReadLatency(ctx context.Context, testFile string) ([]float64, error) {
	file, useDirectIO, err := directio.OpenFileWithFallback(testFile, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("延迟读取测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	blockSize := 4096 // 4KB
	buf := directio.AlignedBlock(blockSize)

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

	// Collect 10000 samples
	numSamples := 10000
	latencies := make([]float64, 0, numSamples)

	for i := 0; i < numSamples; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Random offset
		blockNum := rand.Int63n(numBlocks)
		offset := blockNum * int64(blockSize)

		if _, err := file.Seek(offset, 0); err != nil {
			return nil, err
		}

		start := time.Now()
		if _, err := file.Read(buf); err != nil {
			continue
		}
		latencyUs := float64(time.Since(start).Nanoseconds()) / 1000.0

		latencies = append(latencies, latencyUs)

		// Send progress periodically
		if i%1000 == 0 {
			b.sendProgress(fmt.Sprintf("Measuring read latency (%d/%d)", i, numSamples), 10+float64(i)/float64(numSamples)*40)
		}
	}

	return latencies, nil
}

// measureWriteLatency measures individual write operation latencies.
func (b *LatencyBenchmark) measureWriteLatency(ctx context.Context, testFile string) ([]float64, error) {
	file, useDirectIO, err := directio.OpenFileWithFallback(testFile, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if !useDirectIO {
		b.addWarning("延迟写入测试：Direct I/O 不可用，已回退到普通 I/O 模式。")
	}

	blockSize := 4096 // 4KB
	buf := directio.AlignedBlock(blockSize)
	for i := range buf {
		buf[i] = byte(rand.Intn(256))
	}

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

	// Collect 10000 samples
	numSamples := 10000
	latencies := make([]float64, 0, numSamples)

	for i := 0; i < numSamples; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Random offset
		blockNum := rand.Int63n(numBlocks)
		offset := blockNum * int64(blockSize)

		if _, err := file.Seek(offset, 0); err != nil {
			return nil, err
		}

		start := time.Now()
		if _, err := file.Write(buf); err != nil {
			return nil, err
		}
		// Sync to measure actual write latency
		file.Sync()
		latencyUs := float64(time.Since(start).Nanoseconds()) / 1000.0

		latencies = append(latencies, latencyUs)

		// Send progress periodically
		if i%1000 == 0 {
			b.sendProgress(fmt.Sprintf("Measuring write latency (%d/%d)", i, numSamples), 50+float64(i)/float64(numSamples)*40)
		}
	}

	return latencies, nil
}

// calculateMetrics calculates latency statistics from samples.
func (b *LatencyBenchmark) calculateMetrics(latencies []float64) models.LatencyMetric {
	if len(latencies) == 0 {
		return models.LatencyMetric{}
	}

	// Sort for percentile calculation
	sorted := make([]float64, len(latencies))
	copy(sorted, latencies)
	sort.Float64s(sorted)

	// Calculate statistics
	var sum float64
	minVal := sorted[0]
	maxVal := sorted[len(sorted)-1]

	for _, v := range sorted {
		sum += v
	}
	avgVal := sum / float64(len(sorted))

	// Percentiles
	p50 := percentile(sorted, 50)
	p90 := percentile(sorted, 90)
	p99 := percentile(sorted, 99)
	p999 := percentile(sorted, 99.9)

	// Generate histogram (unused for now, but kept for future use)
	_ = b.generateHistogram(sorted)

	return models.LatencyMetric{
		MinUs:  minVal,
		MaxUs:  maxVal,
		AvgUs:  avgVal,
		P50Us:  p50,
		P90Us:  p90,
		P99Us:  p99,
		P999Us: p999,
	}
}

// percentile calculates the p-th percentile of sorted data.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	index := int(float64(len(sorted)-1) * p / 100.0)
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return sorted[index]
}

// generateHistogram creates histogram buckets from latency data.
func (b *LatencyBenchmark) generateHistogram(sorted []float64) []models.HistogramBucket {
	if len(sorted) == 0 {
		return nil
	}

	// Create logarithmic buckets
	buckets := []models.HistogramBucket{
		{RangeStartUs: 0, RangeEndUs: 10},
		{RangeStartUs: 10, RangeEndUs: 50},
		{RangeStartUs: 50, RangeEndUs: 100},
		{RangeStartUs: 100, RangeEndUs: 500},
		{RangeStartUs: 500, RangeEndUs: 1000},
		{RangeStartUs: 1000, RangeEndUs: 5000},
		{RangeStartUs: 5000, RangeEndUs: 10000},
		{RangeStartUs: 10000, RangeEndUs: 50000},
		{RangeStartUs: 50000, RangeEndUs: 100000},
		{RangeStartUs: 100000, RangeEndUs: 1000000},
	}

	for _, v := range sorted {
		for i := range buckets {
			if v >= buckets[i].RangeStartUs && v < buckets[i].RangeEndUs {
				buckets[i].Count++
				break
			}
		}
	}

	// Filter out empty buckets
	result := make([]models.HistogramBucket, 0)
	for _, bucket := range buckets {
		if bucket.Count > 0 {
			result = append(result, bucket)
		}
	}

	return result
}

// createTestFile creates a test file for latency testing.
func (b *LatencyBenchmark) createTestFile(path string) error {
	file, _, err := directio.OpenFileWithFallback(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	blockSize := 1024 * 1024 // 1MB
	buf := directio.AlignedBlock(blockSize)
	for i := range buf {
		buf[i] = byte(rand.Intn(256))
	}

	// Create 512MB test file
	testSize := int64(512 * 1024 * 1024)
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

func (b *LatencyBenchmark) sendProgress(message string, percent float64) {
	if b.hub != nil {
		b.hub.SendProgress(b.taskID, websocket.ProgressPayload{
			Phase:           "Latency Test",
			PercentComplete: percent,
			Message:         message,
		})
	}
}

// addWarning adds a warning message (deduplicates).
func (b *LatencyBenchmark) addWarning(msg string) {
	for _, w := range b.warnings {
		if w == msg {
			return
		}
	}
	b.warnings = append(b.warnings, msg)
}

// GetWarnings returns collected warnings.
func (b *LatencyBenchmark) GetWarnings() []string {
	return b.warnings
}
