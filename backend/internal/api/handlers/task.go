package handlers

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"disk-benchmark/internal/benchmark"
	"disk-benchmark/internal/models"
	"disk-benchmark/internal/websocket"
)

// CreateTaskRequest represents a request to create a new task.
type CreateTaskRequest struct {
	DiskPath   string `json:"disk_path" binding:"required"`
	TestType   string `json:"test_type" binding:"required"`
	FileSize   int64  `json:"file_size"`
	BlockSize  int    `json:"block_size"`
	Iterations int    `json:"iterations"`
}

// TaskHandler handles task-related requests.
type TaskHandler struct {
	manager *benchmark.Manager
	hub     *websocket.Hub
}

// NewTaskHandler creates a new TaskHandler.
func NewTaskHandler(manager *benchmark.Manager, hub *websocket.Hub) *TaskHandler {
	return &TaskHandler{
		manager: manager,
		hub:     hub,
	}
}

// ListTasks returns all tasks.
func (h *TaskHandler) ListTasks(c *gin.Context) {
	tasks := h.manager.ListTasks()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"tasks": tasks,
			"total": len(tasks),
		},
	})
}

// CreateTask creates a new benchmark task.
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": err.Error(),
			},
		})
		return
	}

	// Set defaults
	fileSize := req.FileSize
	if fileSize == 0 {
		// Use smaller default for faster tests
		if req.TestType == "blocksize" || req.TestType == "full" {
			fileSize = 512 * 1024 * 1024 // 512MB for block size and full tests
		} else {
			fileSize = 1024 * 1024 * 1024 // 1GB for other tests
		}
	}

	blockSize := req.BlockSize
	if blockSize == 0 {
		blockSize = 1024 * 1024 // 1MB default
	}

	iterations := req.Iterations
	if iterations == 0 {
		iterations = 3
	}

	// Check if the directory is writable before creating the task
	testPath := fmt.Sprintf("%s/.disk-benchmark-test-check", req.DiskPath)
	if err := checkWritePermission(testPath); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "PERMISSION_DENIED",
				"message": fmt.Sprintf("Cannot write to directory %s: %v. Please choose a directory with write permissions.", req.DiskPath, err),
			},
		})
		return
	}

	config := models.TestConfig{
		DiskPath:   req.DiskPath,
		FileSize:   fileSize,
		BlockSize:  blockSize,
		Iterations: iterations,
		QueueDepth: 1,
	}

	task, err := h.manager.CreateTask(config, models.TaskType(req.TestType))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "CREATE_TASK_ERROR",
				"message": err.Error(),
			},
		})
		return
	}

	// Set target path
	task.TargetPath = req.DiskPath

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    task,
	})
}

// GetTask returns a specific task.
func (h *TaskHandler) GetTask(c *gin.Context) {
	taskID := c.Param("taskId")

	task, err := h.manager.GetTask(taskID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "TASK_NOT_FOUND",
				"message": err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    task,
	})
}

// StartTask starts a pending task.
func (h *TaskHandler) StartTask(c *gin.Context) {
	taskID := c.Param("taskId")

	if err := h.manager.StartTask(context.Background(), taskID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "START_TASK_ERROR",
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

// CancelTask cancels a running task.
func (h *TaskHandler) CancelTask(c *gin.Context) {
	taskID := c.Param("taskId")

	if err := h.manager.CancelTask(taskID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "CANCEL_TASK_ERROR",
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

// DeleteTask deletes a completed task.
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	taskID := c.Param("taskId")

	if err := h.manager.DeleteTask(taskID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "DELETE_TASK_ERROR",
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

// checkWritePermission checks if we can write to the specified directory
func checkWritePermission(testPath string) error {
	// Try to create a small test file
	file, err := os.Create(testPath)
	if err != nil {
		return err
	}
	file.Close()
	
	// Clean up the test file
	os.Remove(testPath)
	return nil
}