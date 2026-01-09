package models

import "time"

// BenchmarkResult contains all test results for a benchmark task
type BenchmarkResult struct {
	TaskID      string           `json:"task_id"`
	Bandwidth   *BandwidthResult `json:"bandwidth,omitempty"`
	BlockSize   *BlockSizeResult `json:"blocksize,omitempty"`
	IOPS        *IOPSResult      `json:"iops,omitempty"`
	Latency     *LatencyResult   `json:"latency,omitempty"`
	Memory      *MemoryResult    `json:"memory,omitempty"`
	SystemInfo  *SystemInfo      `json:"system_info"`
	GeneratedAt time.Time        `json:"generated_at"`
	Warnings    []string         `json:"warnings,omitempty"`
}

// NewBenchmarkResult creates a new result with system info
func NewBenchmarkResult(taskID string, sysInfo *SystemInfo) *BenchmarkResult {
	return &BenchmarkResult{
		TaskID:      taskID,
		SystemInfo:  sysInfo,
		GeneratedAt: time.Now(),
	}
}

// BandwidthResult contains sequential read/write bandwidth results
type BandwidthResult struct {
	SequentialRead  BandwidthMetric `json:"sequential_read"`
	SequentialWrite BandwidthMetric `json:"sequential_write"`
}

// BandwidthMetric represents a single bandwidth measurement
type BandwidthMetric struct {
	BandwidthMBps float64 `json:"bandwidth_mb_s"`
	BlockSize     int     `json:"block_size"`
	FileSize      int64   `json:"file_size"`
	Duration      float64 `json:"duration"`
}

// NewBandwidthResult creates a new bandwidth result
func NewBandwidthResult() *BandwidthResult {
	return &BandwidthResult{}
}

// BlockSizeResult contains block size benchmark results
type BlockSizeResult struct {
	Results               []BlockSizeEntry `json:"results"`
	OptimalBlockSize      int              `json:"optimal_block_size"`
	OptimalReadBlock      int              `json:"optimal_read_block"`
	OptimalWriteBlock     int              `json:"optimal_write_block"`
	OptimalReadBandwidth  float64          `json:"optimal_read_bandwidth"`
	OptimalWriteBandwidth float64          `json:"optimal_write_bandwidth"`
}

// BlockSizeEntry represents performance data for a specific block size
type BlockSizeEntry struct {
	BlockSize         int     `json:"block_size"`
	ReadMBps          float64 `json:"read_mb_s"`
	WriteMBps         float64 `json:"write_mb_s"`
	ReadBandwidthMBps float64 `json:"read_bandwidth_mb_s"`
	WriteBandwidthMBps float64 `json:"write_bandwidth_mb_s"`
	ReadIOPS          float64 `json:"read_iops"`
	WriteIOPS         float64 `json:"write_iops"`
}

// BlockSizeMetric is an alias for BlockSizeEntry
type BlockSizeMetric = BlockSizeEntry

// NewBlockSizeResult creates a new block size result
func NewBlockSizeResult() *BlockSizeResult {
	return &BlockSizeResult{
		Results: make([]BlockSizeEntry, 0),
	}
}

// AddEntry adds a block size entry and updates optimal values
func (r *BlockSizeResult) AddEntry(entry BlockSizeEntry) {
	r.Results = append(r.Results, entry)
	r.updateOptimal()
}

func (r *BlockSizeResult) updateOptimal() {
	var maxRead, maxWrite float64
	for _, e := range r.Results {
		if e.ReadMBps > maxRead {
			maxRead = e.ReadMBps
			r.OptimalReadBlock = e.BlockSize
		}
		if e.WriteMBps > maxWrite {
			maxWrite = e.WriteMBps
			r.OptimalWriteBlock = e.BlockSize
		}
	}
}

// IOPSResult contains random I/O performance results
type IOPSResult struct {
	RandomRead  IOPSMetric `json:"random_read"`
	RandomWrite IOPSMetric `json:"random_write"`
}

// IOPSMetric represents a single IOPS measurement
type IOPSMetric struct {
	IOPS      float64 `json:"iops"`
	BlockSize int     `json:"block_size"`
	Duration  float64 `json:"duration"`
}

// NewIOPSResult creates a new IOPS result
func NewIOPSResult() *IOPSResult {
	return &IOPSResult{}
}

// LatencyResult contains I/O latency distribution results
type LatencyResult struct {
	ReadLatency  LatencyMetric     `json:"read_latency"`
	WriteLatency LatencyMetric     `json:"write_latency"`
	Histogram    []HistogramBucket `json:"histogram"`
}

// LatencyMetric represents latency statistics
type LatencyMetric struct {
	MinUs  float64 `json:"min_us"`
	MaxUs  float64 `json:"max_us"`
	AvgUs  float64 `json:"avg_us"`
	P50Us  float64 `json:"p50_us"`
	P90Us  float64 `json:"p90_us"`
	P99Us  float64 `json:"p99_us"`
	P999Us float64 `json:"p999_us"`
}

// HistogramBucket represents a latency distribution bucket
type HistogramBucket struct {
	RangeStartUs float64 `json:"range_start_us"`
	RangeEndUs   float64 `json:"range_end_us"`
	Count        int     `json:"count"`
}

// NewLatencyResult creates a new latency result
func NewLatencyResult() *LatencyResult {
	return &LatencyResult{
		Histogram: make([]HistogramBucket, 0),
	}
}

// MemoryResult contains memory performance comparison results
type MemoryResult struct {
	ReadMBps       float64 `json:"read_mb_s"`
	WriteMBps      float64 `json:"write_mb_s"`
	CopyMBps       float64 `json:"copy_mb_s"`
	DiskReadRatio  float64 `json:"disk_read_ratio"`
	DiskWriteRatio float64 `json:"disk_write_ratio"`
}

// MemoryCompareResult is an alias for MemoryResult for compatibility
type MemoryCompareResult = MemoryResult

// NewMemoryResult creates a new memory result
func NewMemoryResult() *MemoryResult {
	return &MemoryResult{}
}

// SetComparison calculates the disk/memory performance ratio
func (r *MemoryResult) SetComparison(diskReadMBps, diskWriteMBps float64) {
	if diskReadMBps > 0 {
		r.DiskReadRatio = r.ReadMBps / diskReadMBps
	}
	if diskWriteMBps > 0 {
		r.DiskWriteRatio = r.WriteMBps / diskWriteMBps
	}
}

// Helper function to calculate average
func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}
