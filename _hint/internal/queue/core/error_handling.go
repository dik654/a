package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrorCategory classifies errors for retry decision making
type ErrorCategory string

const (
	ErrorCategoryRetryable      ErrorCategory = "retryable"
	ErrorCategoryPermanent      ErrorCategory = "permanent"
	ErrorCategoryRateLimit      ErrorCategory = "rate_limit"
	ErrorCategoryInfrastructure ErrorCategory = "infrastructure"
	ErrorCategoryValidation     ErrorCategory = "validation"
	ErrorCategoryNetwork        ErrorCategory = "network"
	ErrorCategoryTimeout        ErrorCategory = "timeout"
)

// TaskError represents an enhanced error with classification and retry information
type TaskError struct {
	Category   ErrorCategory
	Code       string
	Message    string
	Cause      error
	Retryable  bool
	RetryAfter *time.Duration
	Context    map[string]interface{}
	Network    string
	TaskUUID   string
	Timestamp  time.Time
}

// Error implements the error interface
func (e *TaskError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s:%s] %s: %v", e.Category, e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s:%s] %s", e.Category, e.Code, e.Message)
}

// Unwrap returns the underlying error
func (e *TaskError) Unwrap() error {
	return e.Cause
}

// IsRetryable returns whether the error should be retried
func (e *TaskError) IsRetryable() bool {
	return e.Retryable
}

// GetRetryAfter returns the suggested retry delay
func (e *TaskError) GetRetryAfter() time.Duration {
	if e.RetryAfter != nil {
		return *e.RetryAfter
	}
	return 0
}

// ErrorClassifier classifies errors into categories for retry logic
type ErrorClassifier struct{}

// NewErrorClassifier creates a new error classifier
func NewErrorClassifier() *ErrorClassifier {
	return &ErrorClassifier{}
}

// ClassifyError analyzes an error and returns a TaskError with appropriate classification
func (ec *ErrorClassifier) ClassifyError(err error, network, taskUUID string) *TaskError {
	if err == nil {
		return nil
	}

	taskErr := &TaskError{
		Cause:     err,
		Network:   network,
		TaskUUID:  taskUUID,
		Timestamp: time.Now(),
		Context:   make(map[string]interface{}),
	}

	// Check if it's already a TaskError
	var existingTaskErr *TaskError
	if errors.As(err, &existingTaskErr) {
		return existingTaskErr
	}

	errMsg := strings.ToLower(err.Error())

	// Context cancellation - not retryable
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		taskErr.Category = ErrorCategoryTimeout
		taskErr.Code = "CONTEXT_CANCELLED"
		taskErr.Message = "Context was cancelled or timed out"
		taskErr.Retryable = false
		return taskErr
	}

	// Network/connection errors - retryable with backoff
	if ec.isNetworkError(errMsg) {
		taskErr.Category = ErrorCategoryNetwork
		taskErr.Code = "NETWORK_ERROR"
		taskErr.Message = "Network connectivity issue"
		taskErr.Retryable = true
		delay := 30 * time.Second
		taskErr.RetryAfter = &delay
		return taskErr
	}

	// Rate limiting - retryable with longer delay
	if ec.isRateLimitError(errMsg) {
		taskErr.Category = ErrorCategoryRateLimit
		taskErr.Code = "RATE_LIMITED"
		taskErr.Message = "Rate limit exceeded"
		taskErr.Retryable = true
		delay := 60 * time.Second
		taskErr.RetryAfter = &delay
		return taskErr
	}

	// Infrastructure errors - retryable
	if ec.isInfrastructureError(errMsg) {
		taskErr.Category = ErrorCategoryInfrastructure
		taskErr.Code = "INFRASTRUCTURE_ERROR"
		taskErr.Message = "Infrastructure or service unavailable"
		taskErr.Retryable = true
		delay := 45 * time.Second
		taskErr.RetryAfter = &delay
		return taskErr
	}

	// Validation errors - not retryable
	if ec.isValidationError(errMsg) {
		taskErr.Category = ErrorCategoryValidation
		taskErr.Code = "VALIDATION_ERROR"
		taskErr.Message = "Input validation failed"
		taskErr.Retryable = false
		return taskErr
	}

	// Blockchain-specific errors
	if ec.isBlockchainError(errMsg) {
		return ec.classifyBlockchainError(errMsg, taskErr)
	}

	// Default: treat as retryable infrastructure error
	taskErr.Category = ErrorCategoryRetryable
	taskErr.Code = "UNKNOWN_ERROR"
	taskErr.Message = "Unknown error occurred"
	taskErr.Retryable = true
	delay := 20 * time.Second
	taskErr.RetryAfter = &delay

	return taskErr
}

// isNetworkError checks if the error is network-related
func (ec *ErrorClassifier) isNetworkError(errMsg string) bool {
	networkKeywords := []string{
		"connection refused",
		"connection reset",
		"connection timeout",
		"network unreachable",
		"no route to host",
		"dns lookup failed",
		"dial tcp",
		"i/o timeout",
		"broken pipe",
	}

	for _, keyword := range networkKeywords {
		if strings.Contains(errMsg, keyword) {
			return true
		}
	}
	return false
}

// isRateLimitError checks if the error is rate limiting related
func (ec *ErrorClassifier) isRateLimitError(errMsg string) bool {
	rateLimitKeywords := []string{
		"rate limit",
		"too many requests",
		"429",
		"quota exceeded",
		"throttled",
		"rate exceeded",
	}

	for _, keyword := range rateLimitKeywords {
		if strings.Contains(errMsg, keyword) {
			return true
		}
	}
	return false
}

// isInfrastructureError checks if the error is infrastructure-related
func (ec *ErrorClassifier) isInfrastructureError(errMsg string) bool {
	infraKeywords := []string{
		"service unavailable",
		"internal server error",
		"502 bad gateway",
		"503 service unavailable",
		"504 gateway timeout",
		"database connection",
		"connection pool",
	}

	for _, keyword := range infraKeywords {
		if strings.Contains(errMsg, keyword) {
			return true
		}
	}
	return false
}

// isValidationError checks if the error is validation-related
func (ec *ErrorClassifier) isValidationError(errMsg string) bool {
	validationKeywords := []string{
		"invalid parameter",
		"invalid input",
		"validation failed",
		"bad request",
		"400",
		"malformed",
		"invalid format",
		"missing required",
	}

	for _, keyword := range validationKeywords {
		if strings.Contains(errMsg, keyword) {
			return true
		}
	}
	return false
}

// isBlockchainError checks if the error is blockchain-specific
func (ec *ErrorClassifier) isBlockchainError(errMsg string) bool {
	blockchainKeywords := []string{
		"insufficient funds",
		"gas",
		"nonce",
		"transaction",
		"block",
		"chain",
		"consensus",
		"mempool",
		"replacement transaction underpriced",
		"already known",
	}

	for _, keyword := range blockchainKeywords {
		if strings.Contains(errMsg, keyword) {
			return true
		}
	}
	return false
}

// classifyBlockchainError provides specific classification for blockchain errors
func (ec *ErrorClassifier) classifyBlockchainError(errMsg string, taskErr *TaskError) *TaskError {
	// Insufficient funds - permanent error
	if strings.Contains(errMsg, "insufficient funds") {
		taskErr.Category = ErrorCategoryPermanent
		taskErr.Code = "INSUFFICIENT_FUNDS"
		taskErr.Message = "Insufficient funds for transaction"
		taskErr.Retryable = false
		return taskErr
	}

	// Gas-related errors - mostly retryable with adjustment
	if strings.Contains(errMsg, "gas") {
		if strings.Contains(errMsg, "gas limit") || strings.Contains(errMsg, "out of gas") {
			taskErr.Category = ErrorCategoryValidation
			taskErr.Code = "GAS_LIMIT_ERROR"
			taskErr.Message = "Gas limit too low or transaction out of gas"
			taskErr.Retryable = false
		} else {
			taskErr.Category = ErrorCategoryRetryable
			taskErr.Code = "GAS_PRICE_ERROR"
			taskErr.Message = "Gas price related issue"
			taskErr.Retryable = true
			delay := 15 * time.Second
			taskErr.RetryAfter = &delay
		}
		return taskErr
	}

	// Nonce errors - retryable
	if strings.Contains(errMsg, "nonce") {
		taskErr.Category = ErrorCategoryRetryable
		taskErr.Code = "NONCE_ERROR"
		taskErr.Message = "Transaction nonce issue"
		taskErr.Retryable = true
		delay := 10 * time.Second
		taskErr.RetryAfter = &delay
		return taskErr
	}

	// Transaction replacement - retryable
	if strings.Contains(errMsg, "replacement transaction underpriced") {
		taskErr.Category = ErrorCategoryRetryable
		taskErr.Code = "REPLACEMENT_UNDERPRICED"
		taskErr.Message = "Replacement transaction underpriced"
		taskErr.Retryable = true
		delay := 20 * time.Second
		taskErr.RetryAfter = &delay
		return taskErr
	}

	// Already known transaction - not retryable (success case)
	if strings.Contains(errMsg, "already known") {
		taskErr.Category = ErrorCategoryValidation
		taskErr.Code = "TRANSACTION_KNOWN"
		taskErr.Message = "Transaction already known to network"
		taskErr.Retryable = false
		return taskErr
	}

	// Default blockchain error - retryable
	taskErr.Category = ErrorCategoryRetryable
	taskErr.Code = "BLOCKCHAIN_ERROR"
	taskErr.Message = "Blockchain operation error"
	taskErr.Retryable = true
	delay := 25 * time.Second
	taskErr.RetryAfter = &delay

	return taskErr
}

// BackoffStrategy defines the interface for retry backoff strategies
type BackoffStrategy interface {
	NextDelay(attempt int, lastError *TaskError) time.Duration
	ShouldRetry(attempt int, lastError *TaskError) bool
	MaxAttempts() int
}

// ExponentialBackoff implements exponential backoff strategy
type ExponentialBackoff struct {
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	Multiplier float64
	MaxRetries int
	Jitter     bool
}

// NewExponentialBackoff creates a new exponential backoff strategy
func NewExponentialBackoff(baseDelay, maxDelay time.Duration, multiplier float64, maxAttempts int) *ExponentialBackoff {
	return &ExponentialBackoff{
		BaseDelay:  baseDelay,
		MaxDelay:   maxDelay,
		Multiplier: multiplier,
		MaxRetries: maxAttempts,
		Jitter:     true,
	}
}

// NextDelay calculates the next retry delay
func (eb *ExponentialBackoff) NextDelay(attempt int, lastError *TaskError) time.Duration {
	if lastError != nil && lastError.RetryAfter != nil {
		return *lastError.RetryAfter
	}

	delay := eb.BaseDelay
	for i := 0; i < attempt; i++ {
		delay = time.Duration(float64(delay) * eb.Multiplier)
		if delay > eb.MaxDelay {
			delay = eb.MaxDelay
			break
		}
	}

	// Add jitter to prevent thundering herd
	if eb.Jitter && delay > 0 {
		jitterFactor := (float64(time.Now().UnixNano()%100)/100.0 - 0.5) * 0.2 // ±10% jitter
		jitter := time.Duration(float64(delay) * jitterFactor)
		delay += jitter
	}

	return delay
}

// ShouldRetry determines if a retry should be attempted
func (eb *ExponentialBackoff) ShouldRetry(attempt int, lastError *TaskError) bool {
	if attempt >= eb.MaxRetries {
		return false
	}

	if lastError != nil && !lastError.IsRetryable() {
		return false
	}

	return true
}

// MaxAttempts returns the maximum number of retry attempts
func (eb *ExponentialBackoff) MaxAttempts() int {
	return eb.MaxRetries
}

// LinearBackoff implements linear backoff strategy
type LinearBackoff struct {
	BaseDelay  time.Duration
	Increment  time.Duration
	MaxDelay   time.Duration
	MaxRetries int
}

// NewLinearBackoff creates a new linear backoff strategy
func NewLinearBackoff(baseDelay, increment, maxDelay time.Duration, maxAttempts int) *LinearBackoff {
	return &LinearBackoff{
		BaseDelay:  baseDelay,
		Increment:  increment,
		MaxDelay:   maxDelay,
		MaxRetries: maxAttempts,
	}
}

// NextDelay calculates the next retry delay
func (lb *LinearBackoff) NextDelay(attempt int, lastError *TaskError) time.Duration {
	if lastError != nil && lastError.RetryAfter != nil {
		return *lastError.RetryAfter
	}

	delay := lb.BaseDelay + time.Duration(attempt)*lb.Increment
	if delay > lb.MaxDelay {
		delay = lb.MaxDelay
	}

	return delay
}

// ShouldRetry determines if a retry should be attempted
func (lb *LinearBackoff) ShouldRetry(attempt int, lastError *TaskError) bool {
	if attempt >= lb.MaxRetries {
		return false
	}

	if lastError != nil && !lastError.IsRetryable() {
		return false
	}

	return true
}

// MaxAttempts returns the maximum number of retry attempts
func (lb *LinearBackoff) MaxAttempts() int {
	return lb.MaxRetries
}

// FixedBackoff implements fixed delay backoff strategy
type FixedBackoff struct {
	Delay      time.Duration
	MaxRetries int
}

// NewFixedBackoff creates a new fixed backoff strategy
func NewFixedBackoff(delay time.Duration, maxAttempts int) *FixedBackoff {
	return &FixedBackoff{
		Delay:      delay,
		MaxRetries: maxAttempts,
	}
}

// NextDelay returns the fixed delay
func (fb *FixedBackoff) NextDelay(attempt int, lastError *TaskError) time.Duration {
	if lastError != nil && lastError.RetryAfter != nil {
		return *lastError.RetryAfter
	}
	return fb.Delay
}

// ShouldRetry determines if a retry should be attempted
func (fb *FixedBackoff) ShouldRetry(attempt int, lastError *TaskError) bool {
	if attempt >= fb.MaxRetries {
		return false
	}

	if lastError != nil && !lastError.IsRetryable() {
		return false
	}

	return true
}

// MaxAttempts returns the maximum number of retry attempts
func (fb *FixedBackoff) MaxAttempts() int {
	return fb.MaxRetries
}

// RetryManager manages retry logic for tasks
type RetryManager struct {
	classifier *ErrorClassifier
	strategies map[ErrorCategory]BackoffStrategy
}

// NewRetryManager creates a new retry manager with default strategies
func NewRetryManager() *RetryManager {
	return &RetryManager{
		classifier: NewErrorClassifier(),
		strategies: map[ErrorCategory]BackoffStrategy{
			ErrorCategoryRetryable:      NewExponentialBackoff(5*time.Second, 5*time.Minute, 2.0, 5),
			ErrorCategoryNetwork:        NewExponentialBackoff(10*time.Second, 10*time.Minute, 2.0, 8),
			ErrorCategoryRateLimit:      NewLinearBackoff(60*time.Second, 30*time.Second, 15*time.Minute, 3),
			ErrorCategoryInfrastructure: NewExponentialBackoff(15*time.Second, 10*time.Minute, 1.5, 6),
			ErrorCategoryTimeout:        NewFixedBackoff(30*time.Second, 3),
		},
	}
}

// ShouldRetry determines if a task should be retried based on error and attempt count
func (rm *RetryManager) ShouldRetry(err error, attempt int, network, taskUUID string) (bool, time.Duration) {
	taskErr := rm.classifier.ClassifyError(err, network, taskUUID)
	if taskErr == nil {
		return false, 0
	}

	strategy, exists := rm.strategies[taskErr.Category]
	if !exists {
		// Default strategy for unknown categories
		strategy = rm.strategies[ErrorCategoryRetryable]
	}

	shouldRetry := strategy.ShouldRetry(attempt, taskErr)
	if !shouldRetry {
		return false, 0
	}

	delay := strategy.NextDelay(attempt, taskErr)
	return true, delay
}

// ClassifyError classifies an error using the internal classifier
func (rm *RetryManager) ClassifyError(err error, network, taskUUID string) *TaskError {
	return rm.classifier.ClassifyError(err, network, taskUUID)
}

// SetStrategy sets a custom backoff strategy for an error category
func (rm *RetryManager) SetStrategy(category ErrorCategory, strategy BackoffStrategy) {
	rm.strategies[category] = strategy
}
