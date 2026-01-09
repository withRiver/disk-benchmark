package handlers

import (
	"net/http"
	"os"
	"os/exec"

	"github.com/gin-gonic/gin"

	"disk-benchmark/internal/benchmark"
)

// SystemHandler handles system-related requests.
type SystemHandler struct{}

// NewSystemHandler creates a new SystemHandler.
func NewSystemHandler() *SystemHandler {
	return &SystemHandler{}
}

// GetSystemInfo returns system information.
func (h *SystemHandler) GetSystemInfo(c *gin.Context) {
	// Get disk path from query, default to /tmp
	diskPath := c.DefaultQuery("path", "/tmp")

	info, err := benchmark.CollectSystemInfo(diskPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "SYSTEM_INFO_ERROR",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    info,
	})
}

// ClearCache clears the system cache.
func (h *SystemHandler) ClearCache(c *gin.Context) {
	// Check if running as root
	if os.Geteuid() != 0 {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "PERMISSION_DENIED",
				"message": "Root privileges required to clear cache",
			},
		})
		return
	}

	// Sync filesystems
	if err := exec.Command("sync").Run(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "SYNC_ERROR",
				"message": err.Error(),
			},
		})
		return
	}

	// Drop caches
	if err := os.WriteFile("/proc/sys/vm/drop_caches", []byte("3"), 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "DROP_CACHE_ERROR",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    nil,
	})
}
