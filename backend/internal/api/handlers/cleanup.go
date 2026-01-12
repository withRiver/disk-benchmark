package handlers

import (
	"net/http"
	"strconv"

	"disk-benchmark/internal/models"
	"disk-benchmark/internal/services"
	"disk-benchmark/internal/websocket"

	"github.com/gin-gonic/gin"
)

// CleanupHandler handles cleanup-related HTTP requests
type CleanupHandler struct {
	cleanupService *services.CleanupService
	hub            *websocket.Hub
}

// NewCleanupHandler creates a new cleanup handler
func NewCleanupHandler(cleanupService *services.CleanupService, hub *websocket.Hub) *CleanupHandler {
	return &CleanupHandler{
		cleanupService: cleanupService,
		hub:            hub,
	}
}

// ScanFiles handles GET /api/v1/cleanup/scan
func (h *CleanupHandler) ScanFiles(c *gin.Context) {
	// Parse query parameters
	directories := c.QueryArray("directories")
	if len(directories) == 0 {
		directories = []string{"/tmp", "/data/workspace"}
	}

	maxAgeHours := 0
	if maxAgeStr := c.Query("max_age_hours"); maxAgeStr != "" {
		if parsed, err := strconv.Atoi(maxAgeStr); err == nil {
			maxAgeHours = parsed
		}
	}

	includeLocked := c.Query("include_locked") == "true"

	// TODO: Use maxAgeHours and includeLocked parameters
	_ = maxAgeHours
	_ = includeLocked

	// Perform scan
	operation, err := h.cleanupService.ScanFiles(c.Request.Context(), directories)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "SCAN_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	// Calculate total size
	var totalSize int64
	for _, file := range operation.Files {
		totalSize += file.Size
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"operation_id":        operation.ID,
			"total_files":         operation.TotalFiles,
			"total_size":          totalSize,
			"files":               operation.Files,
			"directories_scanned": operation.Directories,
			"scan_duration_ms":    operation.Duration.Milliseconds(),
		},
	})
}

// ExecuteCleanup handles POST /api/v1/cleanup/execute
func (h *CleanupHandler) ExecuteCleanup(c *gin.Context) {
	var request models.CleanupExecuteRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "Invalid request body",
				"details": gin.H{"error": err.Error()},
			},
		})
		return
	}

	if !request.Confirm {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "CONFIRMATION_REQUIRED",
				"message": "Explicit confirmation required for cleanup operation",
			},
		})
		return
	}

	// TODO: Check if benchmark tests are running (T038)
	// For now, assume no conflicts

	// Execute cleanup
	err := h.cleanupService.ExecuteCleanup(c.Request.Context(), request.OperationID, request.TaskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "CLEANUP_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"success": true,
		"data": gin.H{
			"operation_id": request.OperationID,
			"task_id":      request.TaskID,
			"message":      "Cleanup operation started",
		},
	})
}

// CancelCleanup handles POST /api/v1/cleanup/cancel/:operationId
func (h *CleanupHandler) CancelCleanup(c *gin.Context) {
	operationID := c.Param("operationId")
	
	err := h.cleanupService.CancelCleanup(operationID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "CANCEL_FAILED",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"operation_id": operationID,
			"message":      "Cleanup operation cancelled",
		},
	})
}

// GetCleanupStatus handles GET /api/v1/cleanup/status/:operationId
func (h *CleanupHandler) GetCleanupStatus(c *gin.Context) {
	operationID := c.Param("operationId")
	
	operation, err := h.cleanupService.GetOperation(operationID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "OPERATION_NOT_FOUND",
				"message": "Cleanup operation not found",
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"operation_id": operation.ID,
			"status":       operation.Status,
			"progress": gin.H{
				"total_files":      operation.TotalFiles,
				"processed_files":  operation.ProcessedFiles,
				"deleted_files":    operation.DeletedFiles,
				"failed_files":     operation.FailedFiles,
				"percent_complete": calculatePercentComplete(operation),
				"space_freed":      operation.SpaceFreed,
			},
		},
	})
}

// GetCleanupSettings handles GET /api/v1/cleanup/settings
func (h *CleanupHandler) GetCleanupSettings(c *gin.Context) {
	settings := h.cleanupService.GetSettings()
	
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    settings,
	})
}

// UpdateCleanupSettings handles PUT /api/v1/cleanup/settings
func (h *CleanupHandler) UpdateCleanupSettings(c *gin.Context) {
	var settings models.CleanupSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "Invalid settings format",
				"details": gin.H{"error": err.Error()},
			},
		})
		return
	}

	if err := h.cleanupService.UpdateSettings(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "INVALID_SETTINGS",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    &settings,
	})
}

// GetCleanupHistory handles GET /api/v1/cleanup/history
func (h *CleanupHandler) GetCleanupHistory(c *gin.Context) {
	// Parse pagination parameters
	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsed, err := strconv.Atoi(limitStr); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	offset := 0
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsed, err := strconv.Atoi(offsetStr); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// TODO: Implement actual history retrieval (T025)
	_ = limit
	_ = offset

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"operations":  []interface{}{},
			"total_count": 0,
			"limit":       limit,
			"offset":      offset,
		},
	})
}

// calculatePercentComplete calculates the completion percentage
func calculatePercentComplete(operation *models.CleanupOperation) float64 {
	if operation.TotalFiles == 0 {
		return 0.0
	}
	return float64(operation.ProcessedFiles) / float64(operation.TotalFiles) * 100.0
}