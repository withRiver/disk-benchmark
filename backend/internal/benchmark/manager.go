// Package benchmark provides disk benchmark functionality.
package benchmark

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"disk-benchmark/internal/models"
	"disk-benchmark/internal/websocket"

	"github.com/google/uuid"
)

// Manager manages benchmark tasks.
type Manager struct {
	tasks   map[string]*models.BenchmarkTask
	mu      sync.RWMutex
	hub     *websocket.Hub
}

// NewManager creates a new benchmark manager.
func NewManager(hub *websocket.Hub) *Manager {
	return &Manager{
		tasks: make(map[string]*models.BenchmarkTask),
		hub:   hub,
	}
}

// CreateTask creates a new benchmark task.
func (m *Manager) CreateTask(config models.TestConfig, taskType models.TaskType) (*models.BenchmarkTask, error) {
	task := &models.BenchmarkTask{
		ID:        uuid.New().String(),
		Type:      taskType,
		Config:    &config,
		Status:    models.TaskStatusPending,
		CreatedAt: time.Now(),
	}

	m.mu.Lock()
	m.tasks[task.ID] = task
	m.mu.Unlock()

	return task, nil
}

// GetTask returns a task by ID.
func (m *Manager) GetTask(taskID string) (*models.BenchmarkTask, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	task, ok := m.tasks[taskID]
	if !ok {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	return task, nil
}

// ListTasks returns all tasks.
func (m *Manager) ListTasks() []*models.BenchmarkTask {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tasks := make([]*models.BenchmarkTask, 0, len(m.tasks))
	for _, task := range m.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// StartTask starts executing a benchmark task.
func (m *Manager) StartTask(ctx context.Context, taskID string) error {
	m.mu.Lock()
	task, ok := m.tasks[taskID]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("task not found: %s", taskID)
	}

	if task.Status != models.TaskStatusPending {
		m.mu.Unlock()
		return fmt.Errorf("task is not in pending state: %s", task.Status)
	}

	task.Status = models.TaskStatusRunning
	task.StartedAt = timePtr(time.Now())
	m.mu.Unlock()

	// Notify status change
	m.hub.SendStatus(taskID, string(models.TaskStatusRunning), "Task started")

	// Run benchmark in background
	go m.runBenchmark(ctx, task)

	return nil
}

// DeleteTask deletes a task from memory.
func (m *Manager) DeleteTask(taskID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	task, ok := m.tasks[taskID]
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}

	// Only allow deletion of completed, failed, or cancelled tasks
	if task.Status == models.TaskStatusRunning || task.Status == models.TaskStatusPending {
		return fmt.Errorf("cannot delete running or pending task: %s", task.Status)
	}

	delete(m.tasks, taskID)
	return nil
}

// CancelTask cancels a running task.
func (m *Manager) CancelTask(taskID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	task, ok := m.tasks[taskID]
	if !ok {
		return fmt.Errorf("task not found: %s", taskID)
	}

	if task.Status != models.TaskStatusRunning && task.Status != models.TaskStatusPending {
		return fmt.Errorf("task cannot be cancelled: %s", task.Status)
	}

	task.Status = models.TaskStatusCancelled
	task.CompletedAt = timePtr(time.Now())

	m.hub.SendStatus(taskID, string(models.TaskStatusCancelled), "Task cancelled")

	return nil
}

// runBenchmark executes the benchmark based on test type.
func (m *Manager) runBenchmark(ctx context.Context, task *models.BenchmarkTask) {
	// Ensure cleanup of test files when benchmark completes or fails
	defer func() {
		if task.Config != nil && task.Config.DiskPath != "" {
			if err := CleanupTaskFiles(task.Config.DiskPath, task.ID); err != nil {
				log.Printf("Warning: failed to cleanup task files: %v", err)
			}
		}
	}()

	defer func() {
		if r := recover(); r != nil {
			log.Printf("Benchmark panic recovered: %v", r)
			m.failTask(task, fmt.Sprintf("internal error: %v", r))
		}
	}()

	// Collect system info
	sysInfo, err := CollectSystemInfo(task.Config.DiskPath)
	if err != nil {
		log.Printf("Warning: failed to collect system info: %v", err)
	}

	// Initialize result
	result := &models.BenchmarkResult{
		TaskID:      task.ID,
		SystemInfo:  sysInfo,
		GeneratedAt: time.Now(),
	}

	// Send initial progress
	m.sendProgress(task.ID, "Initializing", 0, 100, 0)

	// Execute based on task type
	switch task.Type {
	case models.TaskTypeBandwidthAll, models.TaskTypeBandwidthRead, models.TaskTypeBandwidthWrite, "bandwidth":
		m.runBandwidthTest(ctx, task, result)
	case models.TaskTypeBlockSize:
		m.runBlockSizeTest(ctx, task, result)
	case models.TaskTypeIOPSAll, models.TaskTypeIOPSRead, models.TaskTypeIOPSWrite, "iops":
		m.runIOPSTest(ctx, task, result)
	case models.TaskTypeLatency:
		m.runLatencyTest(ctx, task, result)
	case models.TaskTypeMemoryCompare:
		m.runMemoryCompareTest(ctx, task, result)
	case models.TaskTypeFull:
		m.runFullTest(ctx, task, result)
	default:
		m.failTask(task, fmt.Sprintf("unknown test type: %s", task.Type))
		return
	}

	// Check if cancelled or failed
	m.mu.RLock()
	if task.Status == models.TaskStatusCancelled || task.Status == models.TaskStatusFailed {
		m.mu.RUnlock()
		return
	}
	m.mu.RUnlock()

	// Complete task
	m.mu.Lock()
	task.Result = result
	task.Status = models.TaskStatusCompleted
	task.CompletedAt = timePtr(time.Now())
	m.mu.Unlock()

	m.hub.SendStatus(task.ID, string(models.TaskStatusCompleted), "Task completed")
	m.sendProgress(task.ID, "Completed", 100, 100, 100)
}

// runBandwidthTest executes bandwidth benchmark.
func (m *Manager) runBandwidthTest(ctx context.Context, task *models.BenchmarkTask, result *models.BenchmarkResult) {
	benchmark := NewBandwidthBenchmark(*task.Config, m.hub, task.ID)
	bandwidthResult, err := benchmark.Run(ctx)
	if err != nil {
		m.failTask(task, fmt.Sprintf("bandwidth test failed: %v", err))
		return
	}
	result.Bandwidth = bandwidthResult
	result.Warnings = append(result.Warnings, benchmark.GetWarnings()...)
}

// runBlockSizeTest executes block size benchmark.
func (m *Manager) runBlockSizeTest(ctx context.Context, task *models.BenchmarkTask, result *models.BenchmarkResult) {
	benchmark := NewBlockSizeBenchmark(*task.Config, m.hub, task.ID)
	blockSizeResult, err := benchmark.Run(ctx)
	if err != nil {
		m.failTask(task, fmt.Sprintf("block size test failed: %v", err))
		return
	}
	result.BlockSize = blockSizeResult
	result.Warnings = append(result.Warnings, benchmark.GetWarnings()...)
}

// runIOPSTest executes IOPS benchmark.
func (m *Manager) runIOPSTest(ctx context.Context, task *models.BenchmarkTask, result *models.BenchmarkResult) {
	benchmark := NewIOPSBenchmark(*task.Config, m.hub, task.ID)
	iopsResult, err := benchmark.Run(ctx)
	if err != nil {
		m.failTask(task, fmt.Sprintf("IOPS test failed: %v", err))
		return
	}
	result.IOPS = iopsResult
	result.Warnings = append(result.Warnings, benchmark.GetWarnings()...)
}

// runLatencyTest executes latency benchmark.
func (m *Manager) runLatencyTest(ctx context.Context, task *models.BenchmarkTask, result *models.BenchmarkResult) {
	benchmark := NewLatencyBenchmark(*task.Config, m.hub, task.ID)
	latencyResult, err := benchmark.Run(ctx)
	if err != nil {
		m.failTask(task, fmt.Sprintf("latency test failed: %v", err))
		return
	}
	result.Latency = latencyResult
	result.Warnings = append(result.Warnings, benchmark.GetWarnings()...)
}

// runMemoryCompareTest executes memory comparison benchmark.
func (m *Manager) runMemoryCompareTest(ctx context.Context, task *models.BenchmarkTask, result *models.BenchmarkResult) {
	benchmark := NewMemoryBenchmark(*task.Config, m.hub, task.ID)
	memoryResult, err := benchmark.Run(ctx)
	if err != nil {
		m.failTask(task, fmt.Sprintf("memory compare test failed: %v", err))
		return
	}
	result.Memory = memoryResult
	result.Warnings = append(result.Warnings, benchmark.GetWarnings()...)
}

// runFullTest executes all benchmarks.
func (m *Manager) runFullTest(ctx context.Context, task *models.BenchmarkTask, result *models.BenchmarkResult) {
	m.sendProgress(task.ID, "Running full test", 5, 100, 5)
	
	// Helper function to check if task was cancelled or failed
	checkTaskStatus := func() bool {
		m.mu.RLock()
		defer m.mu.RUnlock()
		return task.Status == models.TaskStatusCancelled || task.Status == models.TaskStatusFailed
	}
	
	// Run bandwidth test
	m.runBandwidthTest(ctx, task, result)
	if checkTaskStatus() {
		return
	}
	m.sendProgress(task.ID, "Bandwidth complete", 25, 100, 25)
	
	// Run block size test
	m.runBlockSizeTest(ctx, task, result)
	if checkTaskStatus() {
		return
	}
	m.sendProgress(task.ID, "Block size complete", 45, 100, 45)
	
	// Run IOPS test
	m.runIOPSTest(ctx, task, result)
	if checkTaskStatus() {
		return
	}
	m.sendProgress(task.ID, "IOPS complete", 65, 100, 65)
	
	// Run latency test
	m.runLatencyTest(ctx, task, result)
	if checkTaskStatus() {
		return
	}
	m.sendProgress(task.ID, "Latency complete", 85, 100, 85)
	
	// Run memory compare test
	m.runMemoryCompareTest(ctx, task, result)
	if checkTaskStatus() {
		return
	}
	m.sendProgress(task.ID, "Memory compare complete", 95, 100, 95)
}

// failTask marks a task as failed.
func (m *Manager) failTask(task *models.BenchmarkTask, errMsg string) {
	m.mu.Lock()
	task.Status = models.TaskStatusFailed
	task.Error = errMsg
	task.CompletedAt = timePtr(time.Now())
	m.mu.Unlock()

	m.hub.SendError(task.ID, "BENCHMARK_ERROR", errMsg)
}

// sendProgress sends a progress update via WebSocket.
func (m *Manager) sendProgress(taskID, phase string, current, total int, percent float64) {
	m.hub.SendProgress(taskID, websocket.ProgressPayload{
		Phase:           phase,
		CurrentStep:     current,
		TotalSteps:      total,
		PercentComplete: percent,
		Message:         phase,
	})
}

func timePtr(t time.Time) *time.Time {
	return &t
}
