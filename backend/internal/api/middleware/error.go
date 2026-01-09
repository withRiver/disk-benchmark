package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIError represents a structured API error response
type APIError struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Common error codes
const (
	ErrCodeNotFound           = "NOT_FOUND"
	ErrCodeBadRequest         = "BAD_REQUEST"
	ErrCodeInternalError      = "INTERNAL_ERROR"
	ErrCodeConflict           = "CONFLICT"
	ErrCodeForbidden          = "FORBIDDEN"
	ErrCodeTaskNotFound       = "TASK_NOT_FOUND"
	ErrCodeDiskFull           = "DISK_FULL"
	ErrCodePermissionDenied   = "PERMISSION_DENIED"
	ErrCodeDirectIONotSupported = "DIRECT_IO_NOT_SUPPORTED"
	ErrCodeDiskDisconnected   = "DISK_DISCONNECTED"
)

// ErrorHandler is a middleware that handles errors and formats them consistently
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there are any errors
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			
			// Default to internal server error
			statusCode := http.StatusInternalServerError
			apiErr := APIError{
				Code:    ErrCodeInternalError,
				Message: err.Error(),
			}

			// Check for custom error types
			if meta, ok := err.Meta.(APIError); ok {
				apiErr = meta
				switch meta.Code {
				case ErrCodeNotFound, ErrCodeTaskNotFound:
					statusCode = http.StatusNotFound
				case ErrCodeBadRequest:
					statusCode = http.StatusBadRequest
				case ErrCodeConflict:
					statusCode = http.StatusConflict
				case ErrCodeForbidden, ErrCodePermissionDenied:
					statusCode = http.StatusForbidden
				}
			}

			c.JSON(statusCode, apiErr)
		}
	}
}

// NewAPIError creates a new API error
func NewAPIError(code, message string) APIError {
	return APIError{
		Code:    code,
		Message: message,
	}
}

// WithDetails adds details to an API error
func (e APIError) WithDetails(details map[string]interface{}) APIError {
	e.Details = details
	return e
}

// AbortWithError aborts the request with an API error
func AbortWithError(c *gin.Context, statusCode int, err APIError) {
	c.AbortWithStatusJSON(statusCode, err)
}

// NotFound returns a 404 error
func NotFound(c *gin.Context, message string) {
	AbortWithError(c, http.StatusNotFound, NewAPIError(ErrCodeNotFound, message))
}

// BadRequest returns a 400 error
func BadRequest(c *gin.Context, message string) {
	AbortWithError(c, http.StatusBadRequest, NewAPIError(ErrCodeBadRequest, message))
}

// InternalError returns a 500 error
func InternalError(c *gin.Context, message string) {
	AbortWithError(c, http.StatusInternalServerError, NewAPIError(ErrCodeInternalError, message))
}

// Conflict returns a 409 error
func Conflict(c *gin.Context, message string) {
	AbortWithError(c, http.StatusConflict, NewAPIError(ErrCodeConflict, message))
}

// Forbidden returns a 403 error
func Forbidden(c *gin.Context, message string) {
	AbortWithError(c, http.StatusForbidden, NewAPIError(ErrCodeForbidden, message))
}
