package cli

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LogLevel represents the logging level.
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// Logger provides structured logging for the CLI.
type Logger struct {
	level   LogLevel
	file    *os.File
	logger  *log.Logger
	enabled bool
}

// NewLogger creates a new logger instance.
func NewLogger(logPath string, level string) (*Logger, error) {
	l := &Logger{
		level:   parseLogLevel(level),
		enabled: logPath != "",
	}

	if !l.enabled {
		l.logger = log.New(io.Discard, "", 0)
		return l, nil
	}

	// Expand ~ to home directory
	if strings.HasPrefix(logPath, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		logPath = filepath.Join(home, logPath[1:])
	}

	// Create log directory if needed
	dir := filepath.Dir(logPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Open log file
	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	l.file = file
	l.logger = log.New(file, "", 0)

	return l, nil
}

// Close closes the log file.
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Debug logs a debug message.
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.level <= LogLevelDebug {
		l.log("DEBUG", format, args...)
	}
}

// Info logs an info message.
func (l *Logger) Info(format string, args ...interface{}) {
	if l.level <= LogLevelInfo {
		l.log("INFO", format, args...)
	}
}

// Warn logs a warning message.
func (l *Logger) Warn(format string, args ...interface{}) {
	if l.level <= LogLevelWarn {
		l.log("WARN", format, args...)
	}
}

// Error logs an error message.
func (l *Logger) Error(format string, args ...interface{}) {
	if l.level <= LogLevelError {
		l.log("ERROR", format, args...)
	}
}

func (l *Logger) log(level, format string, args ...interface{}) {
	if !l.enabled {
		return
	}

	timestamp := time.Now().Format(time.RFC3339Nano)
	message := fmt.Sprintf(format, args...)
	l.logger.Printf("%s %-5s %s", timestamp, level, message)
}

func parseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return LogLevelDebug
	case "info":
		return LogLevelInfo
	case "warn", "warning":
		return LogLevelWarn
	case "error":
		return LogLevelError
	default:
		return LogLevelInfo
	}
}

// NullLogger is a no-op logger.
type NullLogger struct{}

func (l *NullLogger) Debug(format string, args ...interface{}) {}
func (l *NullLogger) Info(format string, args ...interface{})  {}
func (l *NullLogger) Warn(format string, args ...interface{})  {}
func (l *NullLogger) Error(format string, args ...interface{}) {}
func (l *NullLogger) Close() error                             { return nil }
