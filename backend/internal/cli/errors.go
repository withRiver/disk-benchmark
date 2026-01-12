package cli

import (
	"fmt"
	"os"
	"strings"
)

// ErrorType represents the type of error.
type ErrorType string

const (
	ErrorTypePermission     ErrorType = "permission"
	ErrorTypeNotFound       ErrorType = "not_found"
	ErrorTypeInsufficientSpace ErrorType = "insufficient_space"
	ErrorTypeInvalidArgs    ErrorType = "invalid_args"
	ErrorTypeTimeout        ErrorType = "timeout"
	ErrorTypeCancelled      ErrorType = "cancelled"
	ErrorTypeIO             ErrorType = "io"
	ErrorTypeConfig         ErrorType = "config"
	ErrorTypeUnknown        ErrorType = "unknown"
)

// CLIError represents a CLI-specific error with resolution suggestions.
type CLIError struct {
	Type       ErrorType
	Message    string
	Suggestion string
	ExitCode   int
}

func (e *CLIError) Error() string {
	return e.Message
}

// FormatError formats an error with suggestions for resolution.
func FormatError(err error) string {
	if err == nil {
		return ""
	}

	cliErr := ClassifyError(err)
	
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Error: %s\n", cliErr.Message))
	
	if cliErr.Suggestion != "" {
		sb.WriteString(fmt.Sprintf("Suggestion: %s\n", cliErr.Suggestion))
	}
	
	return sb.String()
}

// ClassifyError classifies an error and provides suggestions.
func ClassifyError(err error) *CLIError {
	if err == nil {
		return nil
	}

	msg := err.Error()
	msgLower := strings.ToLower(msg)

	// Permission errors
	if strings.Contains(msgLower, "permission denied") {
		return &CLIError{
			Type:       ErrorTypePermission,
			Message:    msg,
			Suggestion: "Run with appropriate permissions or choose a directory you have write access to.",
			ExitCode:   ExitPermissionDenied,
		}
	}

	// Not found errors
	if strings.Contains(msgLower, "does not exist") || strings.Contains(msgLower, "no such file") {
		return &CLIError{
			Type:       ErrorTypeNotFound,
			Message:    msg,
			Suggestion: "Verify the path exists and is accessible.",
			ExitCode:   ExitInvalidArgs,
		}
	}

	// Insufficient space
	if strings.Contains(msgLower, "insufficient") || strings.Contains(msgLower, "no space") {
		return &CLIError{
			Type:       ErrorTypeInsufficientSpace,
			Message:    msg,
			Suggestion: "Free up disk space or reduce the test file size with --file-size.",
			ExitCode:   ExitInsufficientSpace,
		}
	}

	// Invalid arguments
	if strings.Contains(msgLower, "invalid") || strings.Contains(msgLower, "unknown") {
		return &CLIError{
			Type:       ErrorTypeInvalidArgs,
			Message:    msg,
			Suggestion: "Run 'disk-benchmark --help' for usage information.",
			ExitCode:   ExitInvalidArgs,
		}
	}

	// Timeout
	if strings.Contains(msgLower, "timeout") || strings.Contains(msgLower, "deadline exceeded") {
		return &CLIError{
			Type:       ErrorTypeTimeout,
			Message:    msg,
			Suggestion: "The operation timed out. Try reducing the file size or check disk responsiveness.",
			ExitCode:   ExitError,
		}
	}

	// Cancelled
	if strings.Contains(msgLower, "cancel") || strings.Contains(msgLower, "context") {
		return &CLIError{
			Type:       ErrorTypeCancelled,
			Message:    "Operation cancelled by user.",
			Suggestion: "",
			ExitCode:   ExitCancelled,
		}
	}

	// Config errors
	if strings.Contains(msgLower, "config") || strings.Contains(msgLower, "yaml") || strings.Contains(msgLower, "json") {
		return &CLIError{
			Type:       ErrorTypeConfig,
			Message:    msg,
			Suggestion: "Check your configuration file syntax. Run 'disk-benchmark config init --force' to reset.",
			ExitCode:   ExitError,
		}
	}

	// I/O errors
	if strings.Contains(msgLower, "i/o") || strings.Contains(msgLower, "read") || strings.Contains(msgLower, "write") {
		return &CLIError{
			Type:       ErrorTypeIO,
			Message:    msg,
			Suggestion: "Check disk health and connectivity. Ensure the disk is not in read-only mode.",
			ExitCode:   ExitError,
		}
	}

	// Unknown error
	return &CLIError{
		Type:       ErrorTypeUnknown,
		Message:    msg,
		Suggestion: "If this error persists, please report it with the full error message.",
		ExitCode:   ExitError,
	}
}

// PrintError prints a formatted error message to stderr.
func PrintError(err error) {
	if err == nil {
		return
	}
	fmt.Fprint(os.Stderr, FormatError(err))
}

// Common error messages
var (
	ErrPathRequired      = fmt.Errorf("path is required")
	ErrInvalidTestType   = fmt.Errorf("invalid test type")
	ErrInvalidFormat     = fmt.Errorf("invalid output format")
	ErrConfigNotFound    = fmt.Errorf("configuration file not found")
	ErrConfigParseError  = fmt.Errorf("failed to parse configuration file")
)
