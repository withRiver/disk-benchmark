package models

import (
	"time"

	"github.com/google/uuid"
)

// TaskType represents the type of benchmark test
type TaskType string

const (
	TaskTypeBandwidthRead  TaskType = "bandwidth_read"
	TaskTypeBandwidthWrite TaskType = "bandwidth_write"
	TaskTypeBandwidthAll   TaskType = "bandwidth_all"
	TaskTypeBlockSize      TaskType = "blocksize"
	TaskTypeIOPSRead       TaskType = "iops_read"
	TaskTypeIOPSWrite      TaskType = "iops_write"
	TaskTypeIOPSAll        TaskType = "iops_all"
	TaskTypeLatency        TaskType = "latency"
	TaskTypeMemoryCompare  TaskType = "memory_compare"
	TaskTypeFull           TaskType = "full"
)

// TaskStatus represents the current status of a benchmark task
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// BenchmarkTask represents a complete performance test task
type BenchmarkTask struct {
	ID          string           `json:"id"`
	Type        TaskType         `json:"type"`
	TargetPath  string           `json:"target_path"`
	Status      TaskStatus       `json:"status"`
	Config      *TestConfig      `json:"config"`
	Result      *BenchmarkResult `json:"result,omitempty"`
	Error       string           `json:"error,omitempty"`
	Progress    float64          `json:"progress"`
	CreatedAt   time.Time        `json:"created_at"`
	StartedAt   *time.Time       `json:"started_at,omitempty"`
	CompletedAt *time.Time       `json:"completed_at,omitempty"`
}

// NewBenchmarkTask creates a new benchmark task with the given parameters
func NewBenchmarkTask(taskType TaskType, targetPath string, config *TestConfig) *BenchmarkTask {
	if config == nil {
		config = DefaultTestConfig()
	}

	return &BenchmarkTask{
		ID:         uuid.New().String(),
		Type:       taskType,
		TargetPath: targetPath,
		Status:     TaskStatusPending,
		Config:     config,
		Progress:   0,
		CreatedAt:  time.Now(),
	}
}

// Start transitions the task to running state
func (t *BenchmarkTask) Start() bool {
	if t.Status != TaskStatusPending {
		return false
	}
	now := time.Now()
	t.Status = TaskStatusRunning
	t.StartedAt = &now
	return true
}

// Complete transitions the task to completed state with result
func (t *BenchmarkTask) Complete(result *BenchmarkResult) bool {
	if t.Status != TaskStatusRunning {
		return false
	}
	now := time.Now()
	t.Status = TaskStatusCompleted
	t.Result = result
	t.Progress = 100
	t.CompletedAt = &now
	return true
}

// Fail transitions the task to failed state with error message
func (t *BenchmarkTask) Fail(errMsg string) bool {
	if t.Status != TaskStatusRunning && t.Status != TaskStatusPending {
		return false
	}
	now := time.Now()
	t.Status = TaskStatusFailed
	t.Error = errMsg
	t.CompletedAt = &now
	return true
}

// Cancel transitions the task to cancelled state
func (t *BenchmarkTask) Cancel() bool {
	if t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed || t.Status == TaskStatusCancelled {
		return false
	}
	now := time.Now()
	t.Status = TaskStatusCancelled
	t.CompletedAt = &now
	return true
}

// UpdateProgress updates the task progress percentage
func (t *BenchmarkTask) UpdateProgress(progress float64) {
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	t.Progress = progress
}

// IsTerminal returns true if the task is in a terminal state
func (t *BenchmarkTask) IsTerminal() bool {
	return t.Status == TaskStatusCompleted ||
		t.Status == TaskStatusFailed ||
		t.Status == TaskStatusCancelled
}

// CanCancel returns true if the task can be cancelled
func (t *BenchmarkTask) CanCancel() bool {
	return t.Status == TaskStatusPending || t.Status == TaskStatusRunning
}
