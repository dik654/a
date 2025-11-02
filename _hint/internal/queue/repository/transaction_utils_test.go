package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestTransactionManagerWithTransactionSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewNoOpTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO test").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = tm.WithTransaction(context.Background(), DefaultTransactionOptions(), func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO test VALUES (1)")
		return err
	})

	if err != nil {
		t.Errorf("WithTransaction failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

func TestTransactionManagerWithTransactionRollback(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewNoOpTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO test").WillReturnError(errors.New("insert failed"))
	mock.ExpectRollback()

	err = tm.WithTransaction(context.Background(), DefaultTransactionOptions(), func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO test VALUES (1)")
		return err
	})

	if err == nil {
		t.Error("Expected WithTransaction to fail")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

func TestTransactionManagerWithTransactionRetry(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewDefaultTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	// First attempt fails with retryable error
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO test").WillReturnError(errors.New("deadlock"))
	mock.ExpectRollback()

	// Second attempt succeeds
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO test").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	opts := &TransactionOptions{
		MaxRetries: 2,
		RetryDelay: 1 * time.Millisecond, // Short delay for testing
	}

	err = tm.WithTransaction(context.Background(), opts, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO test VALUES (1)")
		if err != nil {
			return WrapDatabaseError("insert", "test", err)
		}
		return nil
	})

	if err != nil {
		t.Errorf("WithTransaction failed after retry: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

func TestTransactionManagerWithTransactionMaxRetriesExceeded(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewNoOpTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	// All attempts fail
	for i := 0; i <= 2; i++ { // MaxRetries + 1
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO test").WillReturnError(errors.New("deadlock"))
		mock.ExpectRollback()
	}

	opts := &TransactionOptions{
		MaxRetries: 2,
		RetryDelay: 1 * time.Millisecond,
	}

	err = tm.WithTransaction(context.Background(), opts, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO test VALUES (1)")
		if err != nil {
			return WrapDatabaseError("insert", "test", err)
		}
		return nil
	})

	if err == nil {
		t.Error("Expected WithTransaction to fail after max retries")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

func TestTransactionManagerWithTransactionContextTimeout(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewNoOpTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Wait for context to timeout
	time.Sleep(2 * time.Millisecond)

	err = tm.WithTransaction(ctx, DefaultTransactionOptions(), func(tx *sql.Tx) error {
		return nil
	})

	if err == nil {
		t.Error("Expected WithTransaction to fail due to context timeout")
	}
	if err != context.DeadlineExceeded {
		t.Errorf("Expected context.DeadlineExceeded, got %v", err)
	}
}

func TestTransactionManagerHealthCheck(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewNoOpTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT 1").WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
	mock.ExpectCommit()

	err = tm.HealthCheck(context.Background())
	if err != nil {
		t.Errorf("HealthCheck failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

func TestDefaultTransactionOptions(t *testing.T) {
	opts := DefaultTransactionOptions()

	if opts.IsolationLevel != sql.LevelReadCommitted {
		t.Errorf("IsolationLevel = %v, want %v", opts.IsolationLevel, sql.LevelReadCommitted)
	}
	if opts.ReadOnly != false {
		t.Errorf("ReadOnly = %v, want false", opts.ReadOnly)
	}
	if opts.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want %v", opts.Timeout, 30*time.Second)
	}
	if opts.MaxRetries != 3 {
		t.Errorf("MaxRetries = %v, want 3", opts.MaxRetries)
	}
	if opts.RetryDelay != 100*time.Millisecond {
		t.Errorf("RetryDelay = %v, want %v", opts.RetryDelay, 100*time.Millisecond)
	}
}

func TestPreparedStatementCache(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	cache := NewPreparedStatementCache(db)

	query := "SELECT \\* FROM test WHERE id = \\?"
	mock.ExpectPrepare(query)

	// First call should prepare the statement
	stmt1, err := cache.GetOrPrepare("SELECT * FROM test WHERE id = ?")
	if err != nil {
		t.Errorf("GetOrPrepare failed: %v", err)
	}
	if stmt1 == nil {
		t.Error("GetOrPrepare returned nil statement")
	}

	// Second call should return cached statement
	stmt2, err := cache.GetOrPrepare("SELECT * FROM test WHERE id = ?")
	if err != nil {
		t.Errorf("GetOrPrepare failed on second call: %v", err)
	}
	if stmt2 != stmt1 {
		t.Error("GetOrPrepare should return cached statement")
	}

	// Close should close all statements
	// Note: sqlmock doesn't easily support mocking statement.Close(),
	// so we just test that Close() doesn't return an error
	err = cache.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

func TestConnectionPoolMonitor(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewDefaultTransactionMetrics()
	monitor := NewConnectionPoolMonitor(db, metrics, 10*time.Millisecond)

	monitor.Start()

	// Let it run for a short time
	time.Sleep(25 * time.Millisecond)

	monitor.Stop()

	// Check that metrics were recorded
	stats := metrics.GetConnectionPoolStats()
	if stats.LastUpdated.IsZero() {
		t.Error("Expected connection pool stats to be updated")
	}
}
