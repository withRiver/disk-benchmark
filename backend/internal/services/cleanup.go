package services

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"disk-benchmark/internal/models"
	"disk-benchmark/internal/websocket"
)

// CleanupService handles file cleanup operations
type CleanupService struct {
	hub        *websocket.Hub
	settings   *models.CleanupSettings
	operations map[string]*models.CleanupOperation
	mutex      sync.RWMutex
}

// NewCleanupService creates a new cleanup service
func NewCleanupService(hub *websocket.Hub) *CleanupService {
	return &CleanupService{
		hub:        hub,
		settings:   models.DefaultCleanupSettings(),
		operations: make(map[string]*models.CleanupOperation),
	}
}

// GetSettings returns the current cleanup settings
func (cs *CleanupService) GetSettings() *models.CleanupSettings {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()
	return cs.settings
}

// UpdateSettings updates the cleanup settings
func (cs *CleanupService) UpdateSettings(settings *models.CleanupSettings) error {
	if err := settings.Validate(); err != nil {
		return err
	}
	
	cs.mutex.Lock()
	defer cs.mutex.Unlock()
	cs.settings = settings
	return nil
}

// ScanFiles discovers test files in the specified directories
func (cs *CleanupService) ScanFiles(ctx context.Context, directories []string) (*models.CleanupOperation, error) {
	operation := &models.CleanupOperation{
		ID:          generateUUID(),
		StartTime:   time.Now(),
		Status:      models.CleanupStatusScanning,
		Directories: directories,
		Files:       make([]models.TestFile, 0),
		Errors:      make([]models.CleanupError, 0),
	}

	// Audit log - operation started
	log.Printf("[CLEANUP-AUDIT] Scan operation started: ID=%s, Directories=%v", operation.ID, directories)

	cs.mutex.Lock()
	cs.operations[operation.ID] = operation
	cs.mutex.Unlock()

	// Scan directories for test files
	for _, dir := range directories {
		files, err := cs.scanDirectory(ctx, dir)
		if err != nil {
			operation.Errors = append(operation.Errors, models.CleanupError{
				Code:        models.ErrorCodeDirectoryNotAccessible,
				Message:     fmt.Sprintf("Failed to scan directory %s: %v", dir, err),
				FilePath:    dir,
				Timestamp:   time.Now(),
				Recoverable: true,
			})
			// Audit log - scan error
			log.Printf("[CLEANUP-AUDIT] Scan error: Operation=%s, Directory=%s, Error=%v", operation.ID, dir, err)
			continue
		}
		operation.Files = append(operation.Files, files...)
	}

	operation.TotalFiles = len(operation.Files)
	operation.Status = models.CleanupStatusConfirming

	// Audit log - scan completed
	log.Printf("[CLEANUP-AUDIT] Scan completed: Operation=%s, FilesFound=%d, Errors=%d", 
		operation.ID, operation.TotalFiles, len(operation.Errors))

	return operation, nil
}

// scanDirectory scans a single directory for test files
func (cs *CleanupService) scanDirectory(ctx context.Context, directory string) ([]models.TestFile, error) {
	var files []models.TestFile

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err != nil {
			// Skip inaccessible files/directories
			return nil
		}

		if info.IsDir() {
			return nil
		}

		if cs.isTestFile(path) {
			// Perform multi-layer validation
			if err := cs.ValidateFile(path); err == nil {
				files = append(files, models.TestFile{
					Path:      path,
					Name:      info.Name(),
					Size:      info.Size(),
					ModTime:   info.ModTime(),
					CreatedBy: cs.extractCreatedBy(info.Name()),
					Status:    models.FileStatusDiscovered,
				})
			}
		}

		return nil
	})

	return files, err
}

// isTestFile checks if a file is a test file that can be safely deleted
func (cs *CleanupService) isTestFile(filePath string) bool {
	fileName := filepath.Base(filePath)

	// Must start with disk-benchmark prefix
	if !strings.HasPrefix(fileName, "disk-benchmark-") {
		return false
	}

	// Must be in allowed directory
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return false
	}

	allowedDirs := []string{"/tmp", "/data/workspace"}
	for _, dir := range allowedDirs {
		if strings.HasPrefix(absPath, dir) {
			return true
		}
	}

	return false
}

// extractCreatedBy extracts the benchmark operation name from filename
func (cs *CleanupService) extractCreatedBy(filename string) string {
	// Extract operation type from filename pattern: disk-benchmark-{operation}-{uuid}.{ext}
	parts := strings.Split(filename, "-")
	if len(parts) >= 3 {
		return parts[2]
	}
	return "unknown"
}

// ValidateFile performs multi-layer validation on a file path
func (cs *CleanupService) ValidateFile(filePath string) error {
	// Layer 1: Prefix validation
	fileName := filepath.Base(filePath)
	if !strings.HasPrefix(fileName, "disk-benchmark-") {
		return &models.CleanupError{
			Code:    models.ErrorCodeInvalidFilePath,
			Message: "File does not have required 'disk-benchmark-' prefix",
			FilePath: filePath,
		}
	}

	// Layer 2: Directory validation
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return &models.CleanupError{
			Code:    models.ErrorCodeInvalidFilePath,
			Message: fmt.Sprintf("Cannot resolve absolute path: %v", err),
			FilePath: filePath,
		}
	}

	allowedDirs := []string{"/tmp", "/data/workspace"}
	validDir := false
	for _, dir := range allowedDirs {
		if strings.HasPrefix(absPath, dir) {
			validDir = true
			break
		}
	}

	if !validDir {
		return &models.CleanupError{
			Code:    models.ErrorCodeInvalidFilePath,
			Message: "File is not in allowed directory (/tmp or /data/workspace)",
			FilePath: filePath,
		}
	}

	// Layer 3: Path traversal protection
	if strings.Contains(filePath, "..") || strings.Contains(filePath, "./") {
		return &models.CleanupError{
			Code:    models.ErrorCodeInvalidFilePath,
			Message: "File path contains path traversal sequences",
			FilePath: filePath,
		}
	}

	// Layer 4: Path length validation
	if len(absPath) > 4096 {
		return &models.CleanupError{
			Code:    models.ErrorCodeInvalidFilePath,
			Message: "File path exceeds maximum length (4096 characters)",
			FilePath: filePath,
		}
	}

	// Layer 5: Optional age validation
	if cs.settings.MaxFileAge > 0 {
		info, err := os.Stat(filePath)
		if err != nil {
			return &models.CleanupError{
				Code:    models.ErrorCodeFileNotFound,
				Message: fmt.Sprintf("Cannot access file: %v", err),
				FilePath: filePath,
			}
		}

		maxAge := time.Duration(cs.settings.MaxFileAge) * time.Hour
		if time.Since(info.ModTime()) > maxAge {
			return &models.CleanupError{
				Code:    models.ErrorCodeInvalidFilePath,
				Message: fmt.Sprintf("File is older than maximum age (%d hours)", cs.settings.MaxFileAge),
				FilePath: filePath,
			}
		}
	}

	return nil
}

// ExecuteCleanup performs the actual file deletion with worker pool
func (cs *CleanupService) ExecuteCleanup(ctx context.Context, operationID, taskID string) error {
	cs.mutex.Lock()
	operation, exists := cs.operations[operationID]
	if !exists {
		cs.mutex.Unlock()
		return fmt.Errorf("operation not found: %s", operationID)
	}
	operation.TaskID = taskID
	operation.Status = models.CleanupStatusCleaning
	cs.mutex.Unlock()

	// Audit log - cleanup execution started
	log.Printf("[CLEANUP-AUDIT] Cleanup execution started: Operation=%s, TaskID=%s, TotalFiles=%d", 
		operationID, taskID, operation.TotalFiles)

	// Start cleanup in goroutine to return immediately
	go cs.performCleanup(ctx, operation)
	
	return nil
}

// performCleanup executes the cleanup operation with worker pool
func (cs *CleanupService) performCleanup(ctx context.Context, operation *models.CleanupOperation) {
	startTime := time.Now()
	
	// Create worker pool
	numWorkers := cs.settings.MaxConcurrentWorkers
	if numWorkers <= 0 {
		numWorkers = 10
	}

	fileChan := make(chan *models.TestFile, len(operation.Files))
	resultChan := make(chan models.FileReport, len(operation.Files))
	
	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go cs.cleanupWorker(ctx, fileChan, resultChan, &wg)
	}

	// Send files to workers
	go func() {
		defer close(fileChan)
		for i := range operation.Files {
			select {
			case fileChan <- &operation.Files[i]:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Collect results and send progress updates
	go func() {
		defer close(resultChan)
		wg.Wait()
	}()

	// Process results
	var fileReports []models.FileReport
	errorCounts := make(map[string]int)
	progressTicker := time.NewTicker(time.Duration(cs.settings.ProgressUpdateInterval) * time.Second)
	defer progressTicker.Stop()

	for {
		select {
		case report, ok := <-resultChan:
			if !ok {
				// All results processed
				cs.finalizeCleanup(operation, fileReports, errorCounts, startTime)
				return
			}
			
			fileReports = append(fileReports, report)
			operation.ProcessedFiles++
			
			if report.Action == "DELETED" {
				operation.DeletedFiles++
				operation.SpaceFreed += report.Size
			} else if report.Action == "FAILED" {
				operation.FailedFiles++
				if report.Error != "" {
					errorCounts[report.Error]++
				}
			}

		case <-progressTicker.C:
			cs.sendProgressUpdate(operation)

		case <-ctx.Done():
			operation.Status = models.CleanupStatusCancelled
			cs.sendCancelledMessage(operation)
			return
		}
	}
}

// cleanupWorker processes files for deletion
func (cs *CleanupService) cleanupWorker(ctx context.Context, fileChan <-chan *models.TestFile, resultChan chan<- models.FileReport, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case file, ok := <-fileChan:
			if !ok {
				return
			}
			
			report := cs.deleteFile(ctx, file)
			
			select {
			case resultChan <- report:
			case <-ctx.Done():
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// deleteFile safely deletes a single file
func (cs *CleanupService) deleteFile(ctx context.Context, file *models.TestFile) models.FileReport {
	startTime := time.Now()
	
	report := models.FileReport{
		Path: file.Path,
		Size: file.Size,
		ProcessingTime: 0,
	}

	// Final validation before deletion
	if err := cs.ValidateFile(file.Path); err != nil {
		report.Action = "FAILED"
		report.Error = err.Error()
		report.ProcessingTime = time.Since(startTime)
		return report
	}

	// Attempt to delete the file
	err := os.Remove(file.Path)
	report.ProcessingTime = time.Since(startTime)

	if err != nil {
		report.Action = "FAILED"
		
		// Categorize the error
		if os.IsNotExist(err) {
			report.Error = models.ErrorCodeFileNotFound
		} else if os.IsPermission(err) {
			report.Error = models.ErrorCodePermissionDenied
		} else if strings.Contains(err.Error(), "device or resource busy") {
			report.Error = models.ErrorCodeFileLocked
		} else {
			report.Error = models.ErrorCodeSystemError
		}
		
		file.Status = models.FileStatusFailed
	} else {
		report.Action = "DELETED"
		file.Status = models.FileStatusDeleted
	}

	return report
}

// sendProgressUpdate sends real-time progress via WebSocket
func (cs *CleanupService) sendProgressUpdate(operation *models.CleanupOperation) {
	if cs.hub == nil || operation.TaskID == "" {
		return
	}

	percentComplete := 0.0
	if operation.TotalFiles > 0 {
		percentComplete = float64(operation.ProcessedFiles) / float64(operation.TotalFiles) * 100.0
	}

	message := websocket.Message{
		Type:   websocket.MessageTypeCleanupProgress,
		TaskID: operation.TaskID,
		Payload: models.CleanupProgressPayload{
			OperationID:     operation.ID,
			Phase:           string(operation.Status),
			CurrentStep:     operation.ProcessedFiles,
			TotalSteps:      operation.TotalFiles,
			PercentComplete: percentComplete,
			FilesDeleted:    operation.DeletedFiles,
			FilesFailed:     operation.FailedFiles,
			SpaceFreed:      operation.SpaceFreed,
		},
	}

	cs.hub.BroadcastMessage(message)
}

// finalizeCleanup completes the cleanup operation
func (cs *CleanupService) finalizeCleanup(operation *models.CleanupOperation, fileReports []models.FileReport, errorCounts map[string]int, startTime time.Time) {
	endTime := time.Now()
	operation.EndTime = &endTime
	operation.Duration = endTime.Sub(startTime)

	// Determine final status
	if operation.FailedFiles == 0 {
		operation.Status = models.CleanupStatusCompleted
	} else if operation.DeletedFiles > 0 {
		operation.Status = models.CleanupStatusCompleted // Partial success
	} else {
		operation.Status = models.CleanupStatusFailed
	}

	// Audit log - cleanup completed
	log.Printf("[CLEANUP-AUDIT] Cleanup completed: Operation=%s, Status=%s, DeletedFiles=%d, FailedFiles=%d, SpaceFreed=%d, Duration=%v", 
		operation.ID, operation.Status, operation.DeletedFiles, operation.FailedFiles, operation.SpaceFreed, operation.Duration)

	// Log individual file operations for audit trail
	for _, report := range fileReports {
		if report.Action == "DELETED" {
			log.Printf("[CLEANUP-AUDIT] File deleted: Operation=%s, Path=%s, Size=%d", 
				operation.ID, report.Path, report.Size)
		} else if report.Action == "FAILED" {
			log.Printf("[CLEANUP-AUDIT] File deletion failed: Operation=%s, Path=%s, Error=%s", 
				operation.ID, report.Path, report.Error)
		}
	}

	// Send final result
	cs.sendResultMessage(operation, fileReports, errorCounts)
}

// sendResultMessage sends the final cleanup result
func (cs *CleanupService) sendResultMessage(operation *models.CleanupOperation, fileReports []models.FileReport, errorCounts map[string]int) {
	if cs.hub == nil || operation.TaskID == "" {
		return
	}

	// Build performance metrics
	performance := models.PerformanceMetrics{
		TotalDuration:    operation.Duration,
		ScanDuration:     0, // TODO: Track scan duration separately
		DeletionDuration: operation.Duration,
	}

	if operation.Duration.Seconds() > 0 {
		performance.FilesPerSecond = float64(operation.DeletedFiles) / operation.Duration.Seconds()
		performance.BytesPerSecond = int64(float64(operation.SpaceFreed) / operation.Duration.Seconds())
	}

	message := websocket.Message{
		Type:   websocket.MessageTypeCleanupResult,
		TaskID: operation.TaskID,
		Payload: models.CleanupResultPayload{
			Success:     operation.Status == models.CleanupStatusCompleted,
			OperationID: operation.ID,
			Status:      string(operation.Status),
			Summary: models.CleanupSummary{
				TotalFiles:   operation.TotalFiles,
				DeletedFiles: operation.DeletedFiles,
				FailedFiles:  operation.FailedFiles,
				SpaceFreed:   operation.SpaceFreed,
				Duration:     operation.Duration,
			},
			Errors:      operation.Errors,
			Performance: performance,
			ReportPath:  "", // TODO: Generate report file
		},
	}

	cs.hub.BroadcastMessage(message)
}

// sendCancelledMessage sends cancellation notification
func (cs *CleanupService) sendCancelledMessage(operation *models.CleanupOperation) {
	if cs.hub == nil || operation.TaskID == "" {
		return
	}

	message := websocket.Message{
		Type:   websocket.MessageTypeCleanupCancelled,
		TaskID: operation.TaskID,
		Payload: map[string]interface{}{
			"operation_id": operation.ID,
			"reason":       "USER_REQUESTED",
			"partial_results": map[string]interface{}{
				"files_processed": operation.ProcessedFiles,
				"files_deleted":   operation.DeletedFiles,
				"files_failed":    operation.FailedFiles,
				"space_freed":     operation.SpaceFreed,
			},
		},
	}

	cs.hub.BroadcastMessage(message)
}

// CancelCleanup cancels an ongoing cleanup operation
func (cs *CleanupService) CancelCleanup(operationID string) error {
	cs.mutex.Lock()
	defer cs.mutex.Unlock()
	
	operation, exists := cs.operations[operationID]
	if !exists {
		return fmt.Errorf("operation not found: %s", operationID)
	}
	
	// Check if operation can be cancelled
	if operation.Status == models.CleanupStatusCompleted || 
	   operation.Status == models.CleanupStatusFailed || 
	   operation.Status == models.CleanupStatusCancelled {
		return fmt.Errorf("operation cannot be cancelled, current status: %s", operation.Status)
	}
	
	// Mark as cancelled
	operation.Status = models.CleanupStatusCancelled
	
	// Audit log - operation cancelled
	log.Printf("[CLEANUP-AUDIT] Cleanup operation cancelled: Operation=%s, TaskID=%s", 
		operationID, operation.TaskID)
	
	// Send cancellation message
	cs.sendCancelledMessage(operation)
	
	return nil
}

// GetOperation returns an operation by ID
func (cs *CleanupService) GetOperation(operationID string) (*models.CleanupOperation, error) {
	cs.mutex.RLock()
	defer cs.mutex.RUnlock()
	
	operation, exists := cs.operations[operationID]
	if !exists {
		return nil, fmt.Errorf("operation not found: %s", operationID)
	}
	
	return operation, nil
}

// generateUUID generates a simple UUID for operations
// TODO: Replace with proper UUID library
func generateUUID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}