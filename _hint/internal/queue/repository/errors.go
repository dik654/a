package repository

import (
	"fmt"
	"time"
)

// ErrorCategory defines the type of repository error for retry logic
type ErrorCategory string

const (
	ErrorCategoryRetryable      ErrorCategory = "retryable"
	ErrorCategoryPermanent      ErrorCategory = "permanent"
	ErrorCategoryRateLimit      ErrorCategory = "rate_limit"
	ErrorCategoryInfrastructure ErrorCategory = "infrastructure"
	ErrorCategoryValidation     ErrorCategory = "validation"
	ErrorCategoryDeadlock       ErrorCategory = "deadlock"
	ErrorCategoryTimeout        ErrorCategory = "timeout"
)

// RepositoryError provides structured error information with retry classification
type RepositoryError struct {
	Operation  string                 `json:"operation"`
	Table      string                 `json:"table"`
	Category   ErrorCategory          `json:"category"`
	Code       string                 `json:"code"`
	Message    string                 `json:"message"`
	Cause      error                  `json:"-"`
	Retryable  bool                   `json:"retryable"`
	RetryAfter *time.Duration         `json:"retry_after,omitempty"`
	Context    map[string]interface{} `json:"context,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
}

// Error implements the error interface
func (e *RepositoryError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("repository error in %s on %s: %s (caused by: %v)",
			e.Operation, e.Table, e.Message, e.Cause)
	}
	return fmt.Sprintf("repository error in %s on %s: %s", e.Operation, e.Table, e.Message)
}

// IsRetryable returns whether this error should be retried
func (e *RepositoryError) IsRetryable() bool {
	return e.Retryable
}

// GetRetryAfter returns the suggested retry delay
func (e *RepositoryError) GetRetryAfter() *time.Duration {
	return e.RetryAfter
}

// GetCategory returns the error category
func (e *RepositoryError) GetCategory() ErrorCategory {
	return e.Category
}

// WithContext adds context information to the error
func (e *RepositoryError) WithContext(key string, value interface{}) *RepositoryError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// NewRepositoryError creates a new repository error with the specified parameters
func NewRepositoryError(operation, table string, category ErrorCategory, message string, cause error) *RepositoryError {
	retryable := isRetryableCategory(category)

	return &RepositoryError{
		Operation: operation,
		Table:     table,
		Category:  category,
		Message:   message,
		Cause:     cause,
		Retryable: retryable,
		Timestamp: time.Now(),
	}
}

// NewRetryableError creates a retryable repository error
func NewRetryableError(operation, table, message string, cause error) *RepositoryError {
	return NewRepositoryError(operation, table, ErrorCategoryRetryable, message, cause)
}

// NewPermanentError creates a permanent repository error
func NewPermanentError(operation, table, message string, cause error) *RepositoryError {
	return NewRepositoryError(operation, table, ErrorCategoryPermanent, message, cause)
}

// NewValidationError creates a validation repository error
func NewValidationError(operation, table, message string, cause error) *RepositoryError {
	return NewRepositoryError(operation, table, ErrorCategoryValidation, message, cause)
}

// NewDeadlockError creates a deadlock repository error with retry delay
func NewDeadlockError(operation, table, message string, cause error) *RepositoryError {
	retryAfter := time.Second * 1 // Default 1 second retry delay for deadlocks
	err := NewRepositoryError(operation, table, ErrorCategoryDeadlock, message, cause)
	err.RetryAfter = &retryAfter
	return err
}

// NewTimeoutError creates a timeout repository error
func NewTimeoutError(operation, table, message string, cause error) *RepositoryError {
	retryAfter := time.Second * 5 // Default 5 second retry delay for timeouts
	err := NewRepositoryError(operation, table, ErrorCategoryTimeout, message, cause)
	err.RetryAfter = &retryAfter
	return err
}

// NewRateLimitError creates a rate limit repository error with retry delay
func NewRateLimitError(operation, table, message string, cause error, retryAfter time.Duration) *RepositoryError {
	err := NewRepositoryError(operation, table, ErrorCategoryRateLimit, message, cause)
	err.RetryAfter = &retryAfter
	return err
}

// isRetryableCategory determines if an error category should be retried
func isRetryableCategory(category ErrorCategory) bool {
	switch category {
	case ErrorCategoryRetryable, ErrorCategoryRateLimit, ErrorCategoryInfrastructure,
		ErrorCategoryDeadlock, ErrorCategoryTimeout:
		return true
	case ErrorCategoryPermanent, ErrorCategoryValidation:
		return false
	default:
		return false
	}
}

// ClassifyDatabaseError analyzes a database error and returns the appropriate category
func ClassifyDatabaseError(err error) ErrorCategory {
	if err == nil {
		return ErrorCategoryPermanent
	}

	errStr := err.Error()

	// MySQL/MariaDB specific error patterns
	switch {
	case containsAny(errStr, []string{"Deadlock", "deadlock", "Lock wait timeout"}):
		return ErrorCategoryDeadlock
	case containsAny(errStr, []string{"connection refused", "connection reset", "connection timeout"}):
		return ErrorCategoryInfrastructure
	case containsAny(errStr, []string{"timeout", "context deadline exceeded"}):
		return ErrorCategoryTimeout
	case containsAny(errStr, []string{"too many connections", "connection limit"}):
		return ErrorCategoryRateLimit
	case containsAny(errStr, []string{"duplicate entry", "unique constraint", "foreign key constraint"}):
		return ErrorCategoryValidation
	case containsAny(errStr, []string{"syntax error", "unknown column", "table doesn't exist"}):
		return ErrorCategoryPermanent
	default:
		return ErrorCategoryRetryable
	}
}

// containsAny checks if the string contains any of the given substrings
func containsAny(s string, substrings []string) bool {
	for _, substr := range substrings {
		if len(s) >= len(substr) {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
		}
	}
	return false
}

// WrapDatabaseError wraps a database error with repository error context
func WrapDatabaseError(operation, table string, cause error) *RepositoryError {
	if cause == nil {
		return nil
	}

	category := ClassifyDatabaseError(cause)
	message := fmt.Sprintf("database operation failed: %v", cause)

	err := NewRepositoryError(operation, table, category, message, cause)

	// Set retry delays for specific categories
	switch category {
	case ErrorCategoryDeadlock:
		retryAfter := time.Second * 1
		err.RetryAfter = &retryAfter
	case ErrorCategoryTimeout:
		retryAfter := time.Second * 5
		err.RetryAfter = &retryAfter
	case ErrorCategoryRateLimit:
		retryAfter := time.Second * 10
		err.RetryAfter = &retryAfter
	}

	return err
}
