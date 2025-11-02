package repository

import (
	"errors"
	"testing"
	"time"
)

func TestRepositoryError(t *testing.T) {
	tests := []struct {
		name          string
		operation     string
		table         string
		category      ErrorCategory
		message       string
		cause         error
		wantRetryable bool
	}{
		{
			name:          "retryable error",
			operation:     "insert",
			table:         "syncer_task",
			category:      ErrorCategoryRetryable,
			message:       "connection failed",
			cause:         errors.New("network error"),
			wantRetryable: true,
		},
		{
			name:          "permanent error",
			operation:     "update",
			table:         "syncer_task",
			category:      ErrorCategoryPermanent,
			message:       "syntax error",
			cause:         errors.New("SQL syntax error"),
			wantRetryable: false,
		},
		{
			name:          "validation error",
			operation:     "select",
			table:         "syncer_task",
			category:      ErrorCategoryValidation,
			message:       "invalid UUID",
			cause:         errors.New("malformed UUID"),
			wantRetryable: false,
		},
		{
			name:          "deadlock error",
			operation:     "delete",
			table:         "syncer_task",
			category:      ErrorCategoryDeadlock,
			message:       "deadlock detected",
			cause:         errors.New("deadlock"),
			wantRetryable: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewRepositoryError(tt.operation, tt.table, tt.category, tt.message, tt.cause)

			if err.Operation != tt.operation {
				t.Errorf("Operation = %v, want %v", err.Operation, tt.operation)
			}
			if err.Table != tt.table {
				t.Errorf("Table = %v, want %v", err.Table, tt.table)
			}
			if err.Category != tt.category {
				t.Errorf("Category = %v, want %v", err.Category, tt.category)
			}
			if err.Message != tt.message {
				t.Errorf("Message = %v, want %v", err.Message, tt.message)
			}
			if err.Cause != tt.cause {
				t.Errorf("Cause = %v, want %v", err.Cause, tt.cause)
			}
			if err.IsRetryable() != tt.wantRetryable {
				t.Errorf("IsRetryable() = %v, want %v", err.IsRetryable(), tt.wantRetryable)
			}
		})
	}
}

func TestRepositoryErrorWithContext(t *testing.T) {
	err := NewRetryableError("insert", "syncer_task", "connection failed", nil)
	err.WithContext("attempt", 3)
	err.WithContext("timeout", "30s")

	if err.Context["attempt"] != 3 {
		t.Errorf("Context[attempt] = %v, want 3", err.Context["attempt"])
	}
	if err.Context["timeout"] != "30s" {
		t.Errorf("Context[timeout] = %v, want 30s", err.Context["timeout"])
	}
}

func TestClassifyDatabaseError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected ErrorCategory
	}{
		{
			name:     "deadlock error",
			err:      errors.New("Deadlock found when trying to get lock"),
			expected: ErrorCategoryDeadlock,
		},
		{
			name:     "connection refused",
			err:      errors.New("connection refused"),
			expected: ErrorCategoryInfrastructure,
		},
		{
			name:     "timeout error",
			err:      errors.New("context deadline exceeded"),
			expected: ErrorCategoryTimeout,
		},
		{
			name:     "duplicate entry",
			err:      errors.New("duplicate entry for key"),
			expected: ErrorCategoryValidation,
		},
		{
			name:     "syntax error",
			err:      errors.New("syntax error near"),
			expected: ErrorCategoryPermanent,
		},
		{
			name:     "unknown error",
			err:      errors.New("some unknown error"),
			expected: ErrorCategoryRetryable,
		},
		{
			name:     "nil error",
			err:      nil,
			expected: ErrorCategoryPermanent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category := ClassifyDatabaseError(tt.err)
			if category != tt.expected {
				t.Errorf("ClassifyDatabaseError() = %v, want %v", category, tt.expected)
			}
		})
	}
}

func TestWrapDatabaseError(t *testing.T) {
	originalErr := errors.New("connection refused")
	wrappedErr := WrapDatabaseError("insert", "syncer_task", originalErr)

	if wrappedErr == nil {
		t.Fatal("WrapDatabaseError returned nil")
	}

	if wrappedErr.Operation != "insert" {
		t.Errorf("Operation = %v, want insert", wrappedErr.Operation)
	}
	if wrappedErr.Table != "syncer_task" {
		t.Errorf("Table = %v, want syncer_task", wrappedErr.Table)
	}
	if wrappedErr.Category != ErrorCategoryInfrastructure {
		t.Errorf("Category = %v, want %v", wrappedErr.Category, ErrorCategoryInfrastructure)
	}
	if wrappedErr.Cause != originalErr {
		t.Errorf("Cause = %v, want %v", wrappedErr.Cause, originalErr)
	}
	if !wrappedErr.IsRetryable() {
		t.Error("Expected error to be retryable")
	}
}

func TestSpecializedErrorConstructors(t *testing.T) {
	t.Run("NewDeadlockError", func(t *testing.T) {
		err := NewDeadlockError("update", "syncer_task", "deadlock detected", nil)
		if err.Category != ErrorCategoryDeadlock {
			t.Errorf("Category = %v, want %v", err.Category, ErrorCategoryDeadlock)
		}
		if err.RetryAfter == nil {
			t.Error("RetryAfter should not be nil for deadlock error")
		}
		if *err.RetryAfter != time.Second {
			t.Errorf("RetryAfter = %v, want %v", *err.RetryAfter, time.Second)
		}
	})

	t.Run("NewTimeoutError", func(t *testing.T) {
		err := NewTimeoutError("select", "syncer_task", "timeout occurred", nil)
		if err.Category != ErrorCategoryTimeout {
			t.Errorf("Category = %v, want %v", err.Category, ErrorCategoryTimeout)
		}
		if err.RetryAfter == nil {
			t.Error("RetryAfter should not be nil for timeout error")
		}
		if *err.RetryAfter != 5*time.Second {
			t.Errorf("RetryAfter = %v, want %v", *err.RetryAfter, 5*time.Second)
		}
	})

	t.Run("NewRateLimitError", func(t *testing.T) {
		retryAfter := 30 * time.Second
		err := NewRateLimitError("insert", "syncer_task", "rate limited", nil, retryAfter)
		if err.Category != ErrorCategoryRateLimit {
			t.Errorf("Category = %v, want %v", err.Category, ErrorCategoryRateLimit)
		}
		if err.RetryAfter == nil {
			t.Error("RetryAfter should not be nil for rate limit error")
		}
		if *err.RetryAfter != retryAfter {
			t.Errorf("RetryAfter = %v, want %v", *err.RetryAfter, retryAfter)
		}
	})
}

func TestContainsAny(t *testing.T) {
	tests := []struct {
		name       string
		s          string
		substrings []string
		expected   bool
	}{
		{
			name:       "contains one substring",
			s:          "this is a deadlock error",
			substrings: []string{"deadlock", "timeout"},
			expected:   true,
		},
		{
			name:       "contains multiple substrings",
			s:          "connection timeout occurred",
			substrings: []string{"connection", "timeout"},
			expected:   true,
		},
		{
			name:       "contains no substrings",
			s:          "unknown error occurred",
			substrings: []string{"deadlock", "timeout"},
			expected:   false,
		},
		{
			name:       "empty string",
			s:          "",
			substrings: []string{"deadlock"},
			expected:   false,
		},
		{
			name:       "empty substrings",
			s:          "some error",
			substrings: []string{},
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := containsAny(tt.s, tt.substrings)
			if result != tt.expected {
				t.Errorf("containsAny() = %v, want %v", result, tt.expected)
			}
		})
	}
}
