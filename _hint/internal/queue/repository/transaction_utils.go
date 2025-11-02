package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// TransactionManager provides utilities for consistent database transaction handling
type TransactionManager struct {
	db      *sql.DB
	metrics TransactionMetrics
}

// TransactionMetrics tracks database operation metrics
type TransactionMetrics interface {
	RecordTransactionDuration(operation string, duration time.Duration, success bool)
	RecordConnectionPoolStats(active, idle int)
	RecordTransactionRetry(operation string, attempt int)
}

// NewTransactionManager creates a new transaction manager instance
func NewTransactionManager(db *sql.DB, metrics TransactionMetrics) *TransactionManager {
	return &TransactionManager{
		db:      db,
		metrics: metrics,
	}
}

// TransactionOptions configures transaction behavior
type TransactionOptions struct {
	IsolationLevel sql.IsolationLevel
	ReadOnly       bool
	Timeout        time.Duration
	MaxRetries     int
	RetryDelay     time.Duration
}

// DefaultTransactionOptions returns sensible defaults for transaction options
func DefaultTransactionOptions() *TransactionOptions {
	return &TransactionOptions{
		IsolationLevel: sql.LevelReadCommitted,
		ReadOnly:       false,
		Timeout:        30 * time.Second,
		MaxRetries:     3,
		RetryDelay:     100 * time.Millisecond,
	}
}

// WithTransaction executes a function within a database transaction with automatic retry logic
func (tm *TransactionManager) WithTransaction(ctx context.Context, opts *TransactionOptions, fn func(*sql.Tx) error) error {
	if opts == nil {
		opts = DefaultTransactionOptions()
	}

	var lastErr error
	for attempt := 0; attempt <= opts.MaxRetries; attempt++ {
		if attempt > 0 {
			tm.metrics.RecordTransactionRetry("transaction", attempt)

			// Apply retry delay with exponential backoff
			delay := time.Duration(attempt) * opts.RetryDelay
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		err := tm.executeTransaction(ctx, opts, fn)
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if repoErr, ok := err.(*RepositoryError); ok {
			if !repoErr.IsRetryable() {
				return err
			}

			// Use error-specific retry delay if provided
			if repoErr.RetryAfter != nil {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(*repoErr.RetryAfter):
				}
			}
		} else {
			// For non-repository errors, classify and decide
			category := ClassifyDatabaseError(err)
			if !isRetryableCategory(category) {
				return WrapDatabaseError("transaction", "unknown", err)
			}
		}
	}

	return fmt.Errorf("transaction failed after %d attempts: %w", opts.MaxRetries+1, lastErr)
}

// executeTransaction performs a single transaction attempt
func (tm *TransactionManager) executeTransaction(ctx context.Context, opts *TransactionOptions, fn func(*sql.Tx) error) error {
	start := time.Now()
	success := false

	defer func() {
		duration := time.Since(start)
		tm.metrics.RecordTransactionDuration("transaction", duration, success)
	}()

	// Apply timeout to context
	if opts.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
	}

	// Begin transaction with options
	txOpts := &sql.TxOptions{
		Isolation: opts.IsolationLevel,
		ReadOnly:  opts.ReadOnly,
	}

	tx, err := tm.db.BeginTx(ctx, txOpts)
	if err != nil {
		return WrapDatabaseError("begin_transaction", "unknown", err)
	}

	// Ensure transaction is always closed
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	// Execute the transaction function
	if err := fn(tx); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return fmt.Errorf("transaction failed and rollback failed: %w (rollback error: %v)", err, rollbackErr)
		}
		return err
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return WrapDatabaseError("commit_transaction", "unknown", err)
	}

	success = true
	return nil
}

// ConnectionPoolMonitor monitors database connection pool health
type ConnectionPoolMonitor struct {
	db      *sql.DB
	metrics TransactionMetrics
	ticker  *time.Ticker
	done    chan struct{}
}

// NewConnectionPoolMonitor creates a new connection pool monitor
func NewConnectionPoolMonitor(db *sql.DB, metrics TransactionMetrics, interval time.Duration) *ConnectionPoolMonitor {
	return &ConnectionPoolMonitor{
		db:      db,
		metrics: metrics,
		ticker:  time.NewTicker(interval),
		done:    make(chan struct{}),
	}
}

// Start begins monitoring the connection pool
func (cpm *ConnectionPoolMonitor) Start() {
	go func() {
		for {
			select {
			case <-cpm.ticker.C:
				cpm.recordPoolStats()
			case <-cpm.done:
				return
			}
		}
	}()
}

// Stop stops the connection pool monitoring
func (cpm *ConnectionPoolMonitor) Stop() {
	cpm.ticker.Stop()
	close(cpm.done)
}

// recordPoolStats records current connection pool statistics
func (cpm *ConnectionPoolMonitor) recordPoolStats() {
	stats := cpm.db.Stats()
	cpm.metrics.RecordConnectionPoolStats(stats.InUse, stats.Idle)
}

// HealthCheck performs a database health check
func (tm *TransactionManager) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return tm.WithTransaction(ctx, &TransactionOptions{
		ReadOnly:   true,
		Timeout:    5 * time.Second,
		MaxRetries: 1,
	}, func(tx *sql.Tx) error {
		var result int
		return tx.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	})
}

// PreparedStatementCache provides caching for prepared statements
type PreparedStatementCache struct {
	db         *sql.DB
	statements map[string]*sql.Stmt
}

// NewPreparedStatementCache creates a new prepared statement cache
func NewPreparedStatementCache(db *sql.DB) *PreparedStatementCache {
	return &PreparedStatementCache{
		db:         db,
		statements: make(map[string]*sql.Stmt),
	}
}

// GetOrPrepare retrieves a cached prepared statement or creates a new one
func (psc *PreparedStatementCache) GetOrPrepare(query string) (*sql.Stmt, error) {
	if stmt, exists := psc.statements[query]; exists {
		return stmt, nil
	}

	stmt, err := psc.db.Prepare(query)
	if err != nil {
		return nil, WrapDatabaseError("prepare_statement", "unknown", err)
	}

	psc.statements[query] = stmt
	return stmt, nil
}

// Close closes all cached prepared statements
func (psc *PreparedStatementCache) Close() error {
	var lastErr error
	for query, stmt := range psc.statements {
		if err := stmt.Close(); err != nil {
			lastErr = fmt.Errorf("failed to close prepared statement for query '%s': %w", query, err)
		}
	}
	psc.statements = make(map[string]*sql.Stmt)
	return lastErr
}
