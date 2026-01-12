package models

import (
	"time"
)

// CleanupStatus represents the current status of a cleanup operation
type CleanupStatus string

const (
	CleanupStatusScanning   CleanupStatus = "SCANNING"
	CleanupStatusConfirming CleanupStatus = "CONFIRMING"
	CleanupStatusCleaning   CleanupStatus = "CLEANING"
	CleanupStatusCompleted  CleanupStatus = "COMPLETED"
	CleanupStatusFailed     CleanupStatus = "FAILED"
	CleanupStatusCancelled  CleanupStatus = "CANCELLED"
)

// FileStatus represents the processing status of an individual file
type FileStatus string

const (
	FileStatusDiscovered FileStatus = "DISCOVERED"
	FileStatusPending    FileStatus = "PENDING"
	FileStatusDeleting   FileStatus = "DELETING"
	FileStatusDeleted    FileStatus = "DELETED"
	FileStatusFailed     FileStatus = "FAILED"
	FileStatusSkipped    FileStatus = "SKIPPED"
)

// CleanupOperation represents a complete file cleanup session
type CleanupOperation struct {
	ID             string          `json:"id"`
	TaskID         string          `json:"task_id"`
	StartTime      time.Time       `json:"start_time"`
	EndTime        *time.Time      `json:"end_time,omitempty"`
	Status         CleanupStatus   `json:"status"`
	TotalFiles     int             `json:"total_files"`
	ProcessedFiles int             `json:"processed_files"`
	DeletedFiles   int             `json:"deleted_files"`
	FailedFiles    int             `json:"failed_files"`
	SpaceFreed     int64           `json:"space_freed"`
	Directories    []string        `json:"directories"`
	Errors         []CleanupError  `json:"errors"`
	Duration       time.Duration   `json:"duration"`
	Files          []TestFile      `json:"files,omitempty"`
}

// TestFile represents an individual test file discovered during cleanup
type TestFile struct {
	Path      string     `json:"path"`
	Name      string     `json:"name"`
	Size      int64      `json:"size"`
	ModTime   time.Time  `json:"mod_time"`
	CreatedBy string     `json:"created_by"`
	TaskID    string     `json:"task_id,omitempty"`
	Status    FileStatus `json:"status"`
	Error     *CleanupError `json:"error,omitempty"`
}

// CleanupError represents a specific error encountered during cleanup
type CleanupError struct {
	Code        string                 `json:"code"`
	Message     string                 `json:"message"`
	FilePath    string                 `json:"file_path,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	Details     map[string]interface{} `json:"details,omitempty"`
	Recoverable bool                   `json:"recoverable"`
}

// Error codes for cleanup operations
const (
	ErrorCodeFileNotFound           = "FILE_NOT_FOUND"
	ErrorCodePermissionDenied       = "PERMISSION_DENIED"
	ErrorCodeFileLocked             = "FILE_LOCKED"
	ErrorCodeDirectoryNotAccessible = "DIRECTORY_NOT_ACCESSIBLE"
	ErrorCodeInvalidFilePath        = "INVALID_FILE_PATH"
	ErrorCodeSystemError            = "SYSTEM_ERROR"
	ErrorCodeOperationCancelled     = "OPERATION_CANCELLED"
	ErrorCodeTaskConflict           = "TASK_CONFLICT"
	ErrorCodeQuotaExceeded          = "QUOTA_EXCEEDED"
	ErrorCodeTimeout                = "TIMEOUT"
)

// CleanupSettings represents user preferences for cleanup operations
type CleanupSettings struct {
	AutoCleanupEnabled      bool `json:"auto_cleanup_enabled"`
	AutoCleanupDelay        int  `json:"auto_cleanup_delay"`        // seconds
	PreserveOnFailure       bool `json:"preserve_on_failure"`
	MaxFileAge              int  `json:"max_file_age"`              // hours, 0 = no limit
	ConfirmationRequired    bool `json:"confirmation_required"`
	MaxConcurrentWorkers    int  `json:"max_concurrent_workers"`
	ProgressUpdateInterval  int  `json:"progress_update_interval"`  // seconds
}

// DefaultCleanupSettings returns the default cleanup settings
func DefaultCleanupSettings() *CleanupSettings {
	return &CleanupSettings{
		AutoCleanupEnabled:     false,
		AutoCleanupDelay:       30,
		PreserveOnFailure:      true,
		MaxFileAge:             0,
		ConfirmationRequired:   true,
		MaxConcurrentWorkers:   10,
		ProgressUpdateInterval: 2,
	}
}

// Validate validates the cleanup settings
func (cs *CleanupSettings) Validate() error {
	if cs.AutoCleanupDelay < 0 || cs.AutoCleanupDelay > 3600 {
		return &CleanupError{
			Code:    ErrorCodeInvalidFilePath,
			Message: "AutoCleanupDelay must be between 0 and 3600 seconds",
		}
	}
	if cs.MaxFileAge < 0 {
		return &CleanupError{
			Code:    ErrorCodeInvalidFilePath,
			Message: "MaxFileAge must be >= 0",
		}
	}
	if cs.MaxConcurrentWorkers < 1 || cs.MaxConcurrentWorkers > 50 {
		return &CleanupError{
			Code:    ErrorCodeInvalidFilePath,
			Message: "MaxConcurrentWorkers must be between 1 and 50",
		}
	}
	if cs.ProgressUpdateInterval < 1 || cs.ProgressUpdateInterval > 60 {
		return &CleanupError{
			Code:    ErrorCodeInvalidFilePath,
			Message: "ProgressUpdateInterval must be between 1 and 60 seconds",
		}
	}
	return nil
}

// CleanupReport represents a summary report of completed cleanup operations
type CleanupReport struct {
	OperationID        string                 `json:"operation_id"`
	Summary            string                 `json:"summary"`
	FilesProcessed     []FileReport           `json:"files_processed"`
	ErrorSummary       map[string]int         `json:"error_summary"`
	PerformanceMetrics PerformanceMetrics     `json:"performance_metrics"`
	GeneratedAt        time.Time              `json:"generated_at"`
}

// FileReport represents the result of processing a single file
type FileReport struct {
	Path           string        `json:"path"`
	Size           int64         `json:"size"`
	Action         string        `json:"action"` // DELETED, SKIPPED, FAILED
	Error          string        `json:"error,omitempty"`
	ProcessingTime time.Duration `json:"processing_time"`
}

// PerformanceMetrics represents performance statistics for cleanup operations
type PerformanceMetrics struct {
	TotalDuration     time.Duration `json:"total_duration"`
	ScanDuration      time.Duration `json:"scan_duration"`
	DeletionDuration  time.Duration `json:"deletion_duration"`
	FilesPerSecond    float64       `json:"files_per_second"`
	BytesPerSecond    int64         `json:"bytes_per_second"`
	PeakMemoryUsage   int64         `json:"peak_memory_usage"`
}

// CleanupScanRequest represents a request to scan for cleanup files
type CleanupScanRequest struct {
	Directories   []string `json:"directories"`
	MaxAgeHours   int      `json:"max_age_hours"`
	IncludeLocked bool     `json:"include_locked"`
}

// CleanupExecuteRequest represents a request to execute cleanup
type CleanupExecuteRequest struct {
	OperationID string                 `json:"operation_id"`
	TaskID      string                 `json:"task_id"`
	Confirm     bool                   `json:"confirm"`
	Settings    map[string]interface{} `json:"settings,omitempty"`
}

// CleanupProgressUpdate represents a WebSocket progress update
type CleanupProgressUpdate struct {
	Type      string                 `json:"type"`
	TaskID    string                 `json:"task_id"`
	Timestamp time.Time              `json:"timestamp"`
	Payload   CleanupProgressPayload `json:"payload"`
}

// CleanupProgressPayload contains the progress data
type CleanupProgressPayload struct {
	OperationID                string  `json:"operation_id"`
	Phase                      string  `json:"phase"`
	CurrentStep                int     `json:"current_step"`
	TotalSteps                 int     `json:"total_steps"`
	PercentComplete            float64 `json:"percent_complete"`
	FilesDeleted               int     `json:"files_deleted"`
	FilesFailed                int     `json:"files_failed"`
	SpaceFreed                 int64   `json:"space_freed"`
	CurrentFile                string  `json:"current_file,omitempty"`
	DeletionRate               float64 `json:"deletion_rate,omitempty"`
	EstimatedRemainingSeconds  int     `json:"estimated_remaining_seconds,omitempty"`
}

// CleanupResult represents the final result of a cleanup operation
type CleanupResult struct {
	Type      string                `json:"type"`
	TaskID    string                `json:"task_id"`
	Timestamp time.Time             `json:"timestamp"`
	Payload   CleanupResultPayload  `json:"payload"`
}

// CleanupResultPayload contains the result data
type CleanupResultPayload struct {
	Success     bool                   `json:"success"`
	OperationID string                 `json:"operation_id"`
	Status      string                 `json:"status"`
	Summary     CleanupSummary         `json:"summary"`
	Errors      []CleanupError         `json:"errors"`
	Performance PerformanceMetrics     `json:"performance"`
	ReportPath  string                 `json:"report_path"`
}

// CleanupSummary contains operation summary statistics
type CleanupSummary struct {
	TotalFiles   int           `json:"total_files"`
	DeletedFiles int           `json:"deleted_files"`
	FailedFiles  int           `json:"failed_files"`
	SpaceFreed   int64         `json:"space_freed"`
	Duration     time.Duration `json:"duration_ms"`
}

// Error implements the error interface for CleanupError
func (e *CleanupError) Error() string {
	return e.Message
}