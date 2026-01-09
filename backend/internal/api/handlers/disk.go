// Package handlers provides HTTP request handlers.
package handlers

import (
	"net/http"
	"os"
	"syscall"

	"github.com/gin-gonic/gin"
)

// DiskInfo represents disk information.
type DiskInfo struct {
	Path         string  `json:"path"`
	Device       string  `json:"device"`
	MountPoint   string  `json:"mount_point"`
	Filesystem   string  `json:"filesystem"`
	TotalBytes   uint64  `json:"total_bytes"`
	FreeBytes    uint64  `json:"free_bytes"`
	UsedBytes    uint64  `json:"used_bytes"`
	UsagePercent float64 `json:"usage_percent"`
	Writable     bool    `json:"writable"`
}

// DiskHandler handles disk-related requests.
type DiskHandler struct{}

// NewDiskHandler creates a new DiskHandler.
func NewDiskHandler() *DiskHandler {
	return &DiskHandler{}
}

// ListDisks returns a list of available disks.
func (h *DiskHandler) ListDisks(c *gin.Context) {
	disks, err := getDisks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "DISK_LIST_ERROR",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    disks,
	})
}

// getDisks returns predefined writable directories for disk benchmarking.
func getDisks() ([]DiskInfo, error) {
	var disks []DiskInfo

	// Only include specific directories suitable for disk benchmarking
	targetDirs := []string{
		"/tmp",
		"/data/workspace",
	}

	for _, dir := range targetDirs {
		if _, err := os.Stat(dir); err != nil {
			// Skip if directory doesn't exist
			continue
		}
		
		// Get disk space info for this directory
		var stat syscall.Statfs_t
		if err := syscall.Statfs(dir, &stat); err != nil {
			continue
		}

		totalBytes := stat.Blocks * uint64(stat.Bsize)
		freeBytes := stat.Bavail * uint64(stat.Bsize)
		usedBytes := totalBytes - freeBytes

		var usagePercent float64
		if totalBytes > 0 {
			usagePercent = float64(usedBytes) / float64(totalBytes) * 100
		}

		writable := isWritable(dir)
		
		disks = append(disks, DiskInfo{
			Path:         dir,
			Device:       "directory",
			MountPoint:   dir,
			Filesystem:   "directory",
			TotalBytes:   totalBytes,
			FreeBytes:    freeBytes,
			UsedBytes:    usedBytes,
			UsagePercent: usagePercent,
			Writable:     writable,
		})
	}

	return disks, nil
}

// isWritable checks if a directory is writable by the current user
func isWritable(path string) bool {
	testFile := path + "/.disk-benchmark-write-test"
	file, err := os.Create(testFile)
	if err != nil {
		return false
	}
	file.Close()
	os.Remove(testFile)
	return true
}
