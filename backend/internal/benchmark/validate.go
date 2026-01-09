package benchmark

import (
	"fmt"
	"os"
	"syscall"

	"disk-benchmark/pkg/directio"
)

// ValidationError represents a validation error with a specific code.
type ValidationError struct {
	Code    string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// Error codes
const (
	ErrCodePathNotExist       = "PATH_NOT_EXIST"
	ErrCodeNoPermission       = "NO_PERMISSION"
	ErrCodeInsufficientSpace  = "INSUFFICIENT_SPACE"
	ErrCodeDirectIONotSupport = "DIRECT_IO_NOT_SUPPORTED"
	ErrCodeNotDirectory       = "NOT_DIRECTORY"
)

// ValidateConfig validates the test configuration.
func ValidateConfig(diskPath string, requiredSpace int64) error {
	// Check if path exists
	info, err := os.Stat(diskPath)
	if os.IsNotExist(err) {
		return &ValidationError{
			Code:    ErrCodePathNotExist,
			Message: fmt.Sprintf("path does not exist: %s", diskPath),
		}
	}
	if err != nil {
		return &ValidationError{
			Code:    ErrCodeNoPermission,
			Message: fmt.Sprintf("cannot access path: %s", err),
		}
	}

	// Check if it's a directory
	if !info.IsDir() {
		return &ValidationError{
			Code:    ErrCodeNotDirectory,
			Message: fmt.Sprintf("path is not a directory: %s", diskPath),
		}
	}

	// Check write permission
	testFile := fmt.Sprintf("%s/.disk-benchmark-permission-test", diskPath)
	f, err := os.Create(testFile)
	if err != nil {
		return &ValidationError{
			Code:    ErrCodeNoPermission,
			Message: fmt.Sprintf("no write permission: %s", diskPath),
		}
	}
	f.Close()
	os.Remove(testFile)

	// Check disk space
	var stat syscall.Statfs_t
	if err := syscall.Statfs(diskPath, &stat); err != nil {
		return &ValidationError{
			Code:    ErrCodeNoPermission,
			Message: fmt.Sprintf("cannot get disk space: %s", err),
		}
	}

	availableSpace := int64(stat.Bavail) * int64(stat.Bsize)
	if availableSpace < requiredSpace {
		return &ValidationError{
			Code:    ErrCodeInsufficientSpace,
			Message: fmt.Sprintf("insufficient disk space: need %d bytes, have %d bytes", requiredSpace, availableSpace),
		}
	}

	// Check Direct I/O support
	if err := ValidateDirectIO(diskPath); err != nil {
		return err
	}

	return nil
}

// ValidateDirectIO checks if Direct I/O is supported on the path.
func ValidateDirectIO(diskPath string) error {
	testFile := fmt.Sprintf("%s/.disk-benchmark-directio-test", diskPath)
	
	// Try to create a file with O_DIRECT
	f, err := directio.OpenFile(testFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		// Clean up any partial file
		os.Remove(testFile)
		return &ValidationError{
			Code:    ErrCodeDirectIONotSupport,
			Message: fmt.Sprintf("Direct I/O not supported on %s: %s", diskPath, err),
		}
	}
	defer func() {
		f.Close()
		os.Remove(testFile)
	}()

	// Try to write with aligned buffer
	buf := directio.AlignedBlock(4096)
	for i := range buf {
		buf[i] = byte(i % 256)
	}

	_, err = f.Write(buf)
	if err != nil {
		return &ValidationError{
			Code:    ErrCodeDirectIONotSupport,
			Message: fmt.Sprintf("Direct I/O write failed on %s: %s", diskPath, err),
		}
	}

	return nil
}

// CheckDiskConnected checks if the disk is still accessible.
func CheckDiskConnected(diskPath string) error {
	_, err := os.Stat(diskPath)
	if os.IsNotExist(err) {
		return &ValidationError{
			Code:    ErrCodePathNotExist,
			Message: fmt.Sprintf("disk disconnected: %s", diskPath),
		}
	}
	if err != nil {
		return &ValidationError{
			Code:    ErrCodeNoPermission,
			Message: fmt.Sprintf("disk access error: %s", err),
		}
	}
	return nil
}
