package core

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestErrorClassifierClassifyError(t *testing.T) {
	classifier := NewErrorClassifier()

	tests := []struct {
		name          string
		err           error
		network       string
		taskUUID      string
		wantCategory  ErrorCategory
		wantRetryable bool
	}{
		{
			name:          "context cancelled",
			err:           context.Canceled,
			network:       "ethereum",
			taskUUID:      "test-uuid",
			wantCategory:  ErrorCategoryTimeout,
			wantRetryable: false,
		},
		{
			name:          "network connection error",
			err:           errors.New("connection refused"),
			network:       "ethereum",
			taskUUID:      "test-uuid",
			wantCategory:  ErrorCategoryNetwork,
			wantRetryable: true,
		},
		{
			name:          "rate limit error",
			err:           errors.New("too many requests"),
			network:       "ethereum",
			taskUUID:      "test-uuid",
			wantCategory:  ErrorCategoryRateLimit,
			wantRetryable: true,
		},
		{
			name:          "validation error",
			err:           errors.New("invalid parameter"),
			network:       "ethereum",
			taskUUID:      "test-uuid",
			wantCategory:  ErrorCategoryValidation,
			wantRetryable: false,
		},
		{
			name:          "insufficient funds",
			err:           errors.New("insufficient funds for transaction"),
			network:       "ethereum",
			taskUUID:      "test-uuid",
			wantCategory:  ErrorCategoryPermanent,
			wantRetryable: false,
		},
		{
			name:          "gas price error",
			err:           errors.New("gas price too low"),
			network:       "ethereum",
			taskUUID:      "test-uuid",
			wantCategory:  ErrorCategoryRetryable,
			wantRetryable: true,
		},
		{
			name:          "nonce error",
			err:           errors.New("nonce too low"),
			network:       "ethereum",
			taskUUID:      "test-uuid",
			wantCategory:  ErrorCategoryRetryable,
			wantRetryable: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			taskErr := classifier.ClassifyError(tt.err, tt.network, tt.taskUUID)

			if taskErr == nil {
				t.Fatal("ClassifyError() returned nil")
			}

			if taskErr.Category != tt.wantCategory {
				t.Errorf("ClassifyError() category = %v, want %v", taskErr.Category, tt.wantCategory)
			}

			if taskErr.Retryable != tt.wantRetryable {
				t.Errorf("ClassifyError() retryable = %v, want %v", taskErr.Retryable, tt.wantRetryable)
			}

			if taskErr.Network != tt.network {
				t.Errorf("ClassifyError() network = %v, want %v", taskErr.Network, tt.network)
			}

			if taskErr.TaskUUID != tt.taskUUID {
				t.Errorf("ClassifyError() taskUUID = %v, want %v", taskErr.TaskUUID, tt.taskUUID)
			}
		})
	}
}

func TestTaskErrorError(t *testing.T) {
	tests := []struct {
		name     string
		taskErr  *TaskError
		expected string
	}{
		{
			name: "error with cause",
			taskErr: &TaskError{
				Category: ErrorCategoryNetwork,
				Code:     "NETWORK_ERROR",
				Message:  "Network connectivity issue",
				Cause:    errors.New("connection refused"),
			},
			expected: "[network:NETWORK_ERROR] Network connectivity issue: connection refused",
		},
		{
			name: "error without cause",
			taskErr: &TaskError{
				Category: ErrorCategoryValidation,
				Code:     "VALIDATION_ERROR",
				Message:  "Input validation failed",
			},
			expected: "[validation:VALIDATION_ERROR] Input validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.taskErr.Error(); got != tt.expected {
				t.Errorf("TaskError.Error() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestExponentialBackoffNextDelay(t *testing.T) {
	backoff := NewExponentialBackoff(1*time.Second, 10*time.Second, 2.0, 5)

	tests := []struct {
		attempt     int
		expectedMin time.Duration
		expectedMax time.Duration
	}{
		{0, 900 * time.Millisecond, 1100 * time.Millisecond},  // 1s ± 10% jitter
		{1, 1800 * time.Millisecond, 2200 * time.Millisecond}, // 2s ± 10% jitter
		{2, 3600 * time.Millisecond, 4400 * time.Millisecond}, // 4s ± 10% jitter
		{3, 7200 * time.Millisecond, 8800 * time.Millisecond}, // 8s ± 10% jitter
		{4, 9 * time.Second, 11 * time.Second},                // 10s (max) ± 10% jitter
	}

	for _, tt := range tests {
		t.Run(string(rune('0'+tt.attempt)), func(t *testing.T) {
			delay := backoff.NextDelay(tt.attempt, nil)

			if delay < tt.expectedMin || delay > tt.expectedMax {
				t.Errorf("NextDelay(%d) = %v, want between %v and %v",
					tt.attempt, delay, tt.expectedMin, tt.expectedMax)
			}
		})
	}
}

func TestExponentialBackoffShouldRetry(t *testing.T) {
	backoff := NewExponentialBackoff(1*time.Second, 10*time.Second, 2.0, 3)

	tests := []struct {
		name      string
		attempt   int
		lastError *TaskError
		expected  bool
	}{
		{
			name:      "first attempt, retryable error",
			attempt:   0,
			lastError: &TaskError{Retryable: true},
			expected:  true,
		},
		{
			name:      "second attempt, retryable error",
			attempt:   1,
			lastError: &TaskError{Retryable: true},
			expected:  true,
		},
		{
			name:      "max attempts reached",
			attempt:   3,
			lastError: &TaskError{Retryable: true},
			expected:  false,
		},
		{
			name:      "non-retryable error",
			attempt:   1,
			lastError: &TaskError{Retryable: false},
			expected:  false,
		},
		{
			name:      "nil error",
			attempt:   1,
			lastError: nil,
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := backoff.ShouldRetry(tt.attempt, tt.lastError); got != tt.expected {
				t.Errorf("ShouldRetry() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestLinearBackoffNextDelay(t *testing.T) {
	backoff := NewLinearBackoff(1*time.Second, 500*time.Millisecond, 5*time.Second, 10)

	tests := []struct {
		attempt  int
		expected time.Duration
	}{
		{0, 1 * time.Second},
		{1, 1500 * time.Millisecond},
		{2, 2 * time.Second},
		{3, 2500 * time.Millisecond},
		{10, 5 * time.Second}, // Should cap at max delay
	}

	for _, tt := range tests {
		t.Run(string(rune('0'+tt.attempt)), func(t *testing.T) {
			delay := backoff.NextDelay(tt.attempt, nil)
			if delay != tt.expected {
				t.Errorf("NextDelay(%d) = %v, want %v", tt.attempt, delay, tt.expected)
			}
		})
	}
}

func TestFixedBackoffNextDelay(t *testing.T) {
	backoff := NewFixedBackoff(2*time.Second, 5)

	for attempt := 0; attempt < 10; attempt++ {
		delay := backoff.NextDelay(attempt, nil)
		if delay != 2*time.Second {
			t.Errorf("NextDelay(%d) = %v, want %v", attempt, delay, 2*time.Second)
		}
	}
}

func TestRetryManagerShouldRetry(t *testing.T) {
	manager := NewRetryManager()

	tests := []struct {
		name         string
		err          error
		attempt      int
		network      string
		taskUUID     string
		wantRetry    bool
		wantDelayMin time.Duration
		wantDelayMax time.Duration
	}{
		{
			name:         "retryable network error",
			err:          errors.New("connection refused"),
			attempt:      1,
			network:      "ethereum",
			taskUUID:     "test-uuid",
			wantRetry:    true,
			wantDelayMin: 8 * time.Second,  // 10s base * 2^0 = 10s, but jitter can reduce
			wantDelayMax: 12 * time.Second, // 10s base * 2^0 = 10s, but jitter can increase
		},
		{
			name:         "non-retryable validation error",
			err:          errors.New("invalid parameter"),
			attempt:      1,
			network:      "ethereum",
			taskUUID:     "test-uuid",
			wantRetry:    false,
			wantDelayMin: 0,
			wantDelayMax: 0,
		},
		{
			name:         "max attempts exceeded",
			err:          errors.New("connection refused"),
			attempt:      10, // Exceeds max attempts for network errors
			network:      "ethereum",
			taskUUID:     "test-uuid",
			wantRetry:    false,
			wantDelayMin: 0,
			wantDelayMax: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shouldRetry, delay := manager.ShouldRetry(tt.err, tt.attempt, tt.network, tt.taskUUID)

			if shouldRetry != tt.wantRetry {
				t.Errorf("ShouldRetry() retry = %v, want %v", shouldRetry, tt.wantRetry)
			}

			if tt.wantRetry {
				if delay < tt.wantDelayMin || delay > tt.wantDelayMax {
					t.Errorf("ShouldRetry() delay = %v, want between %v and %v",
						delay, tt.wantDelayMin, tt.wantDelayMax)
				}
			} else {
				if delay != 0 {
					t.Errorf("ShouldRetry() delay = %v, want 0 for non-retryable", delay)
				}
			}
		})
	}
}

func TestErrorClassifierIsNetworkError(t *testing.T) {
	classifier := NewErrorClassifier()

	tests := []struct {
		errMsg   string
		expected bool
	}{
		{"connection refused", true},
		{"connection reset", true},
		{"network unreachable", true},
		{"dial tcp: timeout", true},
		{"i/o timeout", true},
		{"invalid parameter", false},
		{"insufficient funds", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.errMsg, func(t *testing.T) {
			if got := classifier.isNetworkError(strings.ToLower(tt.errMsg)); got != tt.expected {
				t.Errorf("isNetworkError(%q) = %v, want %v", tt.errMsg, got, tt.expected)
			}
		})
	}
}

func TestErrorClassifierIsBlockchainError(t *testing.T) {
	classifier := NewErrorClassifier()

	tests := []struct {
		errMsg   string
		expected bool
	}{
		{"insufficient funds for transaction", true},
		{"gas price too low", true},
		{"nonce too low", true},
		{"transaction already known", true},
		{"replacement transaction underpriced", true},
		{"connection refused", false},
		{"invalid parameter", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.errMsg, func(t *testing.T) {
			if got := classifier.isBlockchainError(strings.ToLower(tt.errMsg)); got != tt.expected {
				t.Errorf("isBlockchainError(%q) = %v, want %v", tt.errMsg, got, tt.expected)
			}
		})
	}
}
