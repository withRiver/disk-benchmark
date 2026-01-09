// Package directio provides Direct I/O utilities for Linux systems.
// All disk I/O operations use O_DIRECT to bypass page cache.
package directio

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	// AlignSize is the alignment size for Direct I/O buffers (4KB)
	AlignSize = 4096

	// MinBlockSize is the minimum block size for Direct I/O
	MinBlockSize = 512
)

// AlignedBuffer represents a memory-aligned buffer for Direct I/O operations
type AlignedBuffer struct {
	data   []byte
	offset int
}

// NewAlignedBuffer creates a new aligned buffer of the specified size
func NewAlignedBuffer(size int) *AlignedBuffer {
	// Allocate extra space for alignment
	data := make([]byte, size+AlignSize)

	// Calculate the offset needed for alignment
	ptr := uintptr(unsafe.Pointer(&data[0]))
	offset := int((AlignSize - (ptr % AlignSize)) % AlignSize)

	return &AlignedBuffer{
		data:   data,
		offset: offset,
	}
}

// Bytes returns the aligned portion of the buffer
func (b *AlignedBuffer) Bytes() []byte {
	return b.data[b.offset:]
}

// Slice returns a slice of the aligned buffer with the specified length
func (b *AlignedBuffer) Slice(length int) []byte {
	return b.data[b.offset : b.offset+length]
}

// OpenFileDirectIO opens a file with O_DIRECT flag for direct I/O
func OpenFileDirectIO(path string, flag int, perm os.FileMode) (*os.File, error) {
	fd, err := syscall.Open(path, flag|syscall.O_DIRECT, uint32(perm))
	if err != nil {
		return nil, fmt.Errorf("failed to open file with O_DIRECT: %w", err)
	}

	return os.NewFile(uintptr(fd), path), nil
}

// CreateFileDirectIO creates a new file with O_DIRECT flag
func CreateFileDirectIO(path string, size int64) (*os.File, error) {
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_CREAT|syscall.O_DIRECT, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to create file with O_DIRECT: %w", err)
	}

	file := os.NewFile(uintptr(fd), path)

	// Preallocate file to the specified size
	if err := file.Truncate(size); err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to preallocate file: %w", err)
	}

	return file, nil
}

// IsAligned checks if a size is properly aligned for Direct I/O
func IsAligned(size int) bool {
	return size%MinBlockSize == 0
}

// AlignUp rounds up a size to the nearest alignment boundary
func AlignUp(size int) int {
	return ((size + AlignSize - 1) / AlignSize) * AlignSize
}

// AlignDown rounds down a size to the nearest alignment boundary
func AlignDown(size int) int {
	return (size / AlignSize) * AlignSize
}

// SupportsDirectIO checks if the filesystem at the given path supports Direct I/O
func SupportsDirectIO(path string) error {
	// Create a temporary test file
	testFile := path + "/.directio_test"
	fd, err := syscall.Open(testFile, syscall.O_RDWR|syscall.O_CREAT|syscall.O_DIRECT, 0644)
	if err != nil {
		return fmt.Errorf("Direct I/O not supported: %w", err)
	}

	syscall.Close(fd)
	os.Remove(testFile)
	return nil
}

// WriteAligned writes data using Direct I/O with proper alignment
func WriteAligned(file *os.File, data []byte, offset int64) (int, error) {
	if !IsAligned(len(data)) {
		return 0, fmt.Errorf("data size %d is not aligned to %d bytes", len(data), MinBlockSize)
	}
	if offset%int64(MinBlockSize) != 0 {
		return 0, fmt.Errorf("offset %d is not aligned to %d bytes", offset, MinBlockSize)
	}

	return file.WriteAt(data, offset)
}

// ReadAligned reads data using Direct I/O with proper alignment
func ReadAligned(file *os.File, data []byte, offset int64) (int, error) {
	if !IsAligned(len(data)) {
		return 0, fmt.Errorf("buffer size %d is not aligned to %d bytes", len(data), MinBlockSize)
	}
	if offset%int64(MinBlockSize) != 0 {
		return 0, fmt.Errorf("offset %d is not aligned to %d bytes", offset, MinBlockSize)
	}

	return file.ReadAt(data, offset)
}

// FillBuffer fills the aligned buffer with a pattern for write testing
func (b *AlignedBuffer) FillPattern(length int, pattern byte) {
	buf := b.Slice(length)
	for i := range buf {
		buf[i] = pattern
	}
}

// OpenFile opens a file with O_DIRECT flag (alias for OpenFileDirectIO)
func OpenFile(path string, flag int, perm os.FileMode) (*os.File, error) {
	return OpenFileDirectIO(path, flag, perm)
}

// OpenFileWithFallback tries to open a file with O_DIRECT, falls back to normal I/O if not supported.
// Returns the file, a boolean indicating if Direct I/O is being used, and any error.
func OpenFileWithFallback(path string, flag int, perm os.FileMode) (*os.File, bool, error) {
	// Try Direct I/O first
	file, err := OpenFileDirectIO(path, flag, perm)
	if err == nil {
		return file, true, nil // Direct I/O succeeded
	}

	// Fall back to normal I/O
	file, err = os.OpenFile(path, flag, perm)
	if err != nil {
		return nil, false, fmt.Errorf("failed to open file: %w", err)
	}
	return file, false, nil // Using buffered I/O
}

// CreateFileWithFallback creates a file with O_DIRECT, falls back to normal I/O if not supported.
// Returns the file, a boolean indicating if Direct I/O is being used, and any error.
func CreateFileWithFallback(path string, size int64) (*os.File, bool, error) {
	// Try Direct I/O first
	file, err := CreateFileDirectIO(path, size)
	if err == nil {
		return file, true, nil // Direct I/O succeeded
	}

	// Fall back to normal I/O
	file, err = os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return nil, false, fmt.Errorf("failed to create file: %w", err)
	}

	// Preallocate file to the specified size
	if err := file.Truncate(size); err != nil {
		file.Close()
		return nil, false, fmt.Errorf("failed to preallocate file: %w", err)
	}

	return file, false, nil // Using buffered I/O
}

// AlignedBlock creates an aligned byte slice of the specified size
func AlignedBlock(size int) []byte {
	buf := NewAlignedBuffer(size)
	return buf.Slice(size)
}
