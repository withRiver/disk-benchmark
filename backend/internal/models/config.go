package models

const (
	// DefaultFileSize is the default test file size (4GB)
	DefaultFileSize int64 = 4 * 1024 * 1024 * 1024

	// DefaultIterations is the minimum number of test iterations
	DefaultIterations = 3

	// DefaultQueueDepth is the default I/O queue depth
	DefaultQueueDepth = 1
)

// DefaultBlockSizes contains the standard block sizes for testing (in bytes)
var DefaultBlockSizes = []int{
	4 * 1024,       // 4KB
	8 * 1024,       // 8KB
	16 * 1024,      // 16KB
	32 * 1024,      // 32KB
	64 * 1024,      // 64KB
	128 * 1024,     // 128KB
	256 * 1024,     // 256KB
	512 * 1024,     // 512KB
	1024 * 1024,    // 1MB
}

// TestConfig represents user-configured test parameters
type TestConfig struct {
	DiskPath   string `json:"disk_path"`
	BlockSize  int    `json:"block_size"`
	BlockSizes []int  `json:"block_sizes"`
	FileSize   int64  `json:"file_size"`
	Iterations int    `json:"iterations"`
	Duration   int    `json:"duration,omitempty"`
	QueueDepth int    `json:"queue_depth"`
}

// DefaultTestConfig returns a TestConfig with default values
func DefaultTestConfig() *TestConfig {
	return &TestConfig{
		BlockSizes: DefaultBlockSizes,
		FileSize:   DefaultFileSize,
		Iterations: DefaultIterations,
		QueueDepth: DefaultQueueDepth,
	}
}

// Validate validates the test configuration
func (c *TestConfig) Validate() error {
	// Only set defaults if values are zero/unset
	if c.FileSize <= 0 {
		c.FileSize = DefaultFileSize
	}

	// Allow any positive iteration count (minimum 1)
	if c.Iterations <= 0 {
		c.Iterations = DefaultIterations
	}

	if len(c.BlockSizes) == 0 {
		c.BlockSizes = DefaultBlockSizes
	}

	// Set default block size if not specified (use largest from BlockSizes)
	if c.BlockSize <= 0 {
		c.BlockSize = c.GetDefaultBlockSize()
	}

	if c.QueueDepth < 1 {
		c.QueueDepth = DefaultQueueDepth
	}

	return nil
}

// GetDefaultBlockSize returns the default block size for bandwidth tests
func (c *TestConfig) GetDefaultBlockSize() int {
	if len(c.BlockSizes) > 0 {
		// Return the largest block size for bandwidth tests
		return c.BlockSizes[len(c.BlockSizes)-1]
	}
	return 1024 * 1024 // 1MB default
}

// GetRandomIOBlockSize returns the block size for random I/O tests (4KB)
func (c *TestConfig) GetRandomIOBlockSize() int {
	return 4 * 1024 // 4KB for random I/O
}
