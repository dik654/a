package repository

import (
	"sync"
	"time"
)

// DefaultTransactionMetrics provides a basic implementation of TransactionMetrics
type DefaultTransactionMetrics struct {
	mu                   sync.RWMutex
	transactionDurations map[string][]time.Duration
	transactionSuccesses map[string]int
	transactionFailures  map[string]int
	retryAttempts        map[string]int
	connectionPoolActive int
	connectionPoolIdle   int
	lastPoolUpdate       time.Time
}

// NewDefaultTransactionMetrics creates a new default metrics implementation
func NewDefaultTransactionMetrics() *DefaultTransactionMetrics {
	return &DefaultTransactionMetrics{
		transactionDurations: make(map[string][]time.Duration),
		transactionSuccesses: make(map[string]int),
		transactionFailures:  make(map[string]int),
		retryAttempts:        make(map[string]int),
	}
}

// RecordTransactionDuration records the duration of a database transaction
func (m *DefaultTransactionMetrics) RecordTransactionDuration(operation string, duration time.Duration, success bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Record duration
	if m.transactionDurations[operation] == nil {
		m.transactionDurations[operation] = make([]time.Duration, 0)
	}
	m.transactionDurations[operation] = append(m.transactionDurations[operation], duration)

	// Keep only last 1000 measurements to prevent memory growth
	if len(m.transactionDurations[operation]) > 1000 {
		m.transactionDurations[operation] = m.transactionDurations[operation][1:]
	}

	// Record success/failure
	if success {
		m.transactionSuccesses[operation]++
	} else {
		m.transactionFailures[operation]++
	}
}

// RecordConnectionPoolStats records connection pool statistics
func (m *DefaultTransactionMetrics) RecordConnectionPoolStats(active, idle int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.connectionPoolActive = active
	m.connectionPoolIdle = idle
	m.lastPoolUpdate = time.Now()
}

// RecordTransactionRetry records a transaction retry attempt
func (m *DefaultTransactionMetrics) RecordTransactionRetry(operation string, attempt int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.retryAttempts[operation] += attempt
}

// GetTransactionStats returns statistics for a specific operation
func (m *DefaultTransactionMetrics) GetTransactionStats(operation string) TransactionStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	durations := m.transactionDurations[operation]
	if len(durations) == 0 {
		return TransactionStats{
			Operation:  operation,
			Count:      0,
			Successes:  m.transactionSuccesses[operation],
			Failures:   m.transactionFailures[operation],
			RetryCount: m.retryAttempts[operation],
		}
	}

	// Calculate statistics
	var total time.Duration
	min := durations[0]
	max := durations[0]

	for _, d := range durations {
		total += d
		if d < min {
			min = d
		}
		if d > max {
			max = d
		}
	}

	avg := total / time.Duration(len(durations))

	return TransactionStats{
		Operation:       operation,
		Count:           len(durations),
		Successes:       m.transactionSuccesses[operation],
		Failures:        m.transactionFailures[operation],
		RetryCount:      m.retryAttempts[operation],
		AverageDuration: avg,
		MinDuration:     min,
		MaxDuration:     max,
		TotalDuration:   total,
	}
}

// GetConnectionPoolStats returns current connection pool statistics
func (m *DefaultTransactionMetrics) GetConnectionPoolStats() ConnectionPoolStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return ConnectionPoolStats{
		ActiveConnections: m.connectionPoolActive,
		IdleConnections:   m.connectionPoolIdle,
		TotalConnections:  m.connectionPoolActive + m.connectionPoolIdle,
		LastUpdated:       m.lastPoolUpdate,
	}
}

// GetAllOperationStats returns statistics for all recorded operations
func (m *DefaultTransactionMetrics) GetAllOperationStats() map[string]TransactionStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[string]TransactionStats)

	// Get all unique operations
	operations := make(map[string]bool)
	for op := range m.transactionDurations {
		operations[op] = true
	}
	for op := range m.transactionSuccesses {
		operations[op] = true
	}
	for op := range m.transactionFailures {
		operations[op] = true
	}

	// Calculate stats for each operation
	for op := range operations {
		stats[op] = m.GetTransactionStats(op)
	}

	return stats
}

// TransactionStats represents statistics for database transactions
type TransactionStats struct {
	Operation       string        `json:"operation"`
	Count           int           `json:"count"`
	Successes       int           `json:"successes"`
	Failures        int           `json:"failures"`
	RetryCount      int           `json:"retry_count"`
	AverageDuration time.Duration `json:"average_duration"`
	MinDuration     time.Duration `json:"min_duration"`
	MaxDuration     time.Duration `json:"max_duration"`
	TotalDuration   time.Duration `json:"total_duration"`
	SuccessRate     float64       `json:"success_rate"`
}

// CalculateSuccessRate calculates the success rate for the transaction stats
func (ts *TransactionStats) CalculateSuccessRate() {
	total := ts.Successes + ts.Failures
	if total > 0 {
		ts.SuccessRate = float64(ts.Successes) / float64(total) * 100
	}
}

// ConnectionPoolStats represents connection pool statistics
type ConnectionPoolStats struct {
	ActiveConnections int       `json:"active_connections"`
	IdleConnections   int       `json:"idle_connections"`
	TotalConnections  int       `json:"total_connections"`
	LastUpdated       time.Time `json:"last_updated"`
}

// NoOpTransactionMetrics provides a no-operation implementation of TransactionMetrics
type NoOpTransactionMetrics struct{}

// NewNoOpTransactionMetrics creates a new no-op metrics implementation
func NewNoOpTransactionMetrics() *NoOpTransactionMetrics {
	return &NoOpTransactionMetrics{}
}

// RecordTransactionDuration does nothing in the no-op implementation
func (m *NoOpTransactionMetrics) RecordTransactionDuration(operation string, duration time.Duration, success bool) {
	// No-op
}

// RecordConnectionPoolStats does nothing in the no-op implementation
func (m *NoOpTransactionMetrics) RecordConnectionPoolStats(active, idle int) {
	// No-op
}

// RecordTransactionRetry does nothing in the no-op implementation
func (m *NoOpTransactionMetrics) RecordTransactionRetry(operation string, attempt int) {
	// No-op
}
