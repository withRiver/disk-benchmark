package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// ValidTestTypes contains all valid test type names.
var ValidTestTypes = []string{
	"bandwidth",
	"blocksize",
	"iops",
	"latency",
	"memory",
	"memory_compare",
	"full",
}

// ValidateTestType validates the test type argument.
func ValidateTestType(testType string) error {
	testType = strings.ToLower(testType)
	for _, valid := range ValidTestTypes {
		if testType == valid {
			return nil
		}
	}
	return fmt.Errorf("unknown test type '%s'. Use 'disk-benchmark list' to see available types", testType)
}

// ValidatePath validates the target directory path.
func ValidatePath(path string) error {
	if path == "" {
		return fmt.Errorf("path is required")
	}

	// Check if path exists
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return fmt.Errorf("directory '%s' does not exist", path)
	}
	if err != nil {
		return fmt.Errorf("failed to access '%s': %w", path, err)
	}

	// Check if it's a directory
	if !info.IsDir() {
		return fmt.Errorf("'%s' is not a directory", path)
	}

	// Check write permission
	if err := checkWritePermission(path); err != nil {
		return err
	}

	return nil
}

// checkWritePermission checks if the current user has write permission.
func checkWritePermission(path string) error {
	testFile := filepath.Join(path, ".disk-benchmark-test")
	f, err := os.Create(testFile)
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("permission denied for '%s'. Run with appropriate permissions", path)
		}
		return fmt.Errorf("cannot write to '%s': %w", path, err)
	}
	f.Close()
	os.Remove(testFile)
	return nil
}

// ValidateOutputPath validates the output file path.
func ValidateOutputPath(path string) error {
	if path == "" {
		return nil // Output to stdout is valid
	}

	// Check if parent directory exists
	dir := filepath.Dir(path)
	info, err := os.Stat(dir)
	if os.IsNotExist(err) {
		return fmt.Errorf("output directory '%s' does not exist", dir)
	}
	if err != nil {
		return fmt.Errorf("failed to access output directory '%s': %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("'%s' is not a directory", dir)
	}

	return nil
}

// PreFlightCheck performs pre-flight checks before running a benchmark.
func PreFlightCheck(path string, requiredSpace int64) error {
	// Validate path
	if err := ValidatePath(path); err != nil {
		return err
	}

	// Check disk space
	if err := checkDiskSpace(path, requiredSpace); err != nil {
		return err
	}

	return nil
}

// checkDiskSpace checks if there's enough disk space.
func checkDiskSpace(path string, requiredBytes int64) error {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return fmt.Errorf("failed to check disk space: %w", err)
	}

	availableBytes := int64(stat.Bavail) * int64(stat.Bsize)
	if availableBytes < requiredBytes {
		return fmt.Errorf("insufficient disk space. Required: %s, Available: %s",
			formatBytes(requiredBytes), formatBytes(availableBytes))
	}

	return nil
}

// ParseFileSize parses a human-readable file size string.
func ParseFileSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, fmt.Errorf("empty file size")
	}

	var multiplier int64 = 1
	var numStr string

	if strings.HasSuffix(s, "GB") {
		multiplier = 1024 * 1024 * 1024
		numStr = strings.TrimSuffix(s, "GB")
	} else if strings.HasSuffix(s, "G") {
		multiplier = 1024 * 1024 * 1024
		numStr = strings.TrimSuffix(s, "G")
	} else if strings.HasSuffix(s, "MB") {
		multiplier = 1024 * 1024
		numStr = strings.TrimSuffix(s, "MB")
	} else if strings.HasSuffix(s, "M") {
		multiplier = 1024 * 1024
		numStr = strings.TrimSuffix(s, "M")
	} else if strings.HasSuffix(s, "KB") {
		multiplier = 1024
		numStr = strings.TrimSuffix(s, "KB")
	} else if strings.HasSuffix(s, "K") {
		multiplier = 1024
		numStr = strings.TrimSuffix(s, "K")
	} else if strings.HasSuffix(s, "B") {
		numStr = strings.TrimSuffix(s, "B")
	} else {
		numStr = s
	}

	numStr = strings.TrimSpace(numStr)
	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid file size: %s", s)
	}

	return int64(num * float64(multiplier)), nil
}

// ParseBlockSize parses a human-readable block size string.
func ParseBlockSize(s string) (int, error) {
	size, err := ParseFileSize(s)
	if err != nil {
		return 0, err
	}
	return int(size), nil
}

// formatBytes formats bytes as a human-readable string.
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// ValidateArgs validates command-line arguments and returns appropriate exit code.
func ValidateArgs(path, testType, format, output string) (int, error) {
	if err := ValidatePath(path); err != nil {
		if strings.Contains(err.Error(), "permission denied") {
			return ExitPermissionDenied, err
		}
		return ExitInvalidArgs, err
	}

	if err := ValidateTestType(testType); err != nil {
		return ExitInvalidArgs, err
	}

	if _, err := ParseOutputFormat(format); err != nil {
		return ExitInvalidArgs, err
	}

	if err := ValidateOutputPath(output); err != nil {
		return ExitInvalidArgs, err
	}

	return ExitSuccess, nil
}
