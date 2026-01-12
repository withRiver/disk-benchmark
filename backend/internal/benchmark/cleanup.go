package benchmark

import (
	"log"
	"os"
	"path/filepath"
	"strings"
)

// CleanupTestFiles removes all test files created by the benchmark.
func CleanupTestFiles(diskPath, taskID string) error {
	patterns := []string{
		".disk-benchmark-test-",
		".disk-benchmark-write-",
		".disk-benchmark-blocksize-",
		".disk-benchmark-iops-",
		".disk-benchmark-latency-",
		".disk-benchmark-memcmp-",
		".disk-benchmark-permission-test",
		".disk-benchmark-directio-test",
	}

	entries, err := os.ReadDir(diskPath)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		for _, pattern := range patterns {
			if strings.HasPrefix(name, pattern) {
				// If taskID is provided, only clean files for this task
				if taskID != "" && !strings.Contains(name, taskID) {
					continue
				}

				filePath := filepath.Join(diskPath, name)
				if err := os.Remove(filePath); err != nil {
					log.Printf("Warning: failed to remove test file %s: %v", filePath, err)
				} else {
					log.Printf("Cleaned up test file: %s", filePath)
				}
			}
		}
	}

	return nil
}

// CleanupAllTestFiles removes all benchmark test files from a directory.
func CleanupAllTestFiles(diskPath string) error {
	return CleanupTestFiles(diskPath, "")
}

// CleanupTaskFiles removes test files for a specific task.
func CleanupTaskFiles(diskPath, taskID string) error {
	return CleanupTestFiles(diskPath, taskID)
}

// ListTestFiles returns a list of test files in the given directory.
func ListTestFiles(diskPath string) ([]string, error) {
	patterns := []string{
		".disk-benchmark-test-",
		".disk-benchmark-write-",
		".disk-benchmark-blocksize-",
		".disk-benchmark-iops-",
		".disk-benchmark-latency-",
		".disk-benchmark-memcmp-",
		".disk-benchmark-permission-test",
		".disk-benchmark-directio-test",
	}

	entries, err := os.ReadDir(diskPath)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		for _, pattern := range patterns {
			if strings.HasPrefix(name, pattern) {
				files = append(files, filepath.Join(diskPath, name))
				break
			}
		}
	}

	return files, nil
}
