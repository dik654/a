package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"fm-go-rpc/internal/queue/models"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestTaskRepositoryErrorHandlingDatabaseFailures tests various database failure scenarios
func TestTaskRepositoryErrorHandlingDatabaseFailures(t *testing.T) {
	tests := []struct {
		name             string
		mockError        error
		expectedCategory ErrorCategory
		shouldRetry      bool
	}{
		{
			name:             "connection refused error",
			mockError:        errors.New("connection refused"),
			expectedCategory: ErrorCategoryInfrastructure,
			shouldRetry:      true,
		},
		{
			name:             "deadlock error",
			mockError:        errors.New("Deadlock found when trying to get lock"),
			expectedCategory: ErrorCategoryDeadlock,
			shouldRetry:      true,
		},
		{
			name:             "timeout error",
			mockError:        errors.New("context deadline exceeded"),
			expectedCategory: ErrorCategoryTimeout,
			shouldRetry:      true,
		},
		{
			name:             "syntax error",
			mockError:        errors.New("syntax error near 'SELECT'"),
			expectedCategory: ErrorCategoryPermanent,
			shouldRetry:      false,
		},
		{
			name:             "duplicate entry error",
			mockError:        errors.New("duplicate entry for key 'PRIMARY'"),
			expectedCategory: ErrorCategoryValidation,
			shouldRetry:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, mock, cleanup := setupTaskRepo(t)
			defer cleanup()

			mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE task_status = \\?").
				WithArgs(models.StatusReady, 10).
				WillReturnError(tt.mockError)

			_, err := repo.FetchReadyTasks(context.Background(), 10)
			if err == nil {
				t.Fatal("Expected error but got none")
			}

			repoErr, ok := err.(*RepositoryError)
			if !ok {
				t.Fatalf("Expected RepositoryError, got %T", err)
			}

			if repoErr.Category != tt.expectedCategory {
				t.Errorf("Category = %v, want %v", repoErr.Category, tt.expectedCategory)
			}

			if repoErr.IsRetryable() != tt.shouldRetry {
				t.Errorf("IsRetryable() = %v, want %v", repoErr.IsRetryable(), tt.shouldRetry)
			}

			if repoErr.Operation != "fetch_ready_tasks" {
				t.Errorf("Operation = %v, want fetch_ready_tasks", repoErr.Operation)
			}

			if repoErr.Table != "syncer_task" {
				t.Errorf("Table = %v, want syncer_task", repoErr.Table)
			}
		})
	}
}

// TestTaskRepositoryTransactionRollback tests transaction rollback behavior
func TestTaskRepositoryTransactionRollbackOnError(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	// First operation succeeds
	mock.ExpectExec("INSERT INTO test_db.syncer_task").
		WithArgs(uint8(1), "ethereum", "ETH", "uuid-1", "0xhash", `{"amount":"100"}`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.InsertTask(context.Background(), tx, 1, "ethereum", "ETH", "uuid-1", "0xhash", `{"amount":"100"}`)
	if err != nil {
		t.Fatalf("First InsertTask failed: %v", err)
	}

	// Second operation fails
	mock.ExpectExec("INSERT INTO test_db.syncer_task").
		WithArgs(uint8(2), "ethereum", "ETH", "uuid-2", "0xhash2", `{"amount":"200"}`).
		WillReturnError(errors.New("duplicate entry for key 'PRIMARY'"))

	err = repo.InsertTask(context.Background(), tx, 2, "ethereum", "ETH", "uuid-2", "0xhash2", `{"amount":"200"}`)
	if err == nil {
		t.Fatal("Expected second InsertTask to fail")
	}

	// Verify it's a validation error (not retryable)
	repoErr, ok := err.(*RepositoryError)
	if !ok {
		t.Fatalf("Expected RepositoryError, got %T", err)
	}
	if repoErr.Category != ErrorCategoryValidation {
		t.Errorf("Category = %v, want %v", repoErr.Category, ErrorCategoryValidation)
	}

	// Rollback should be called
	mock.ExpectRollback()
	if rollbackErr := tx.Rollback(); rollbackErr != nil {
		t.Fatalf("Rollback failed: %v", rollbackErr)
	}
}

// TestTaskRepositoryTransactionRollbackOnCommitFailure tests rollback when commit fails
func TestTaskRepository_TransactionRollback_OnCommitFailure(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	// Operation succeeds
	mock.ExpectExec("INSERT INTO test_db.syncer_task").
		WithArgs(uint8(1), "ethereum", "ETH", "uuid-1", "0xhash", `{"amount":"100"}`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.InsertTask(context.Background(), tx, 1, "ethereum", "ETH", "uuid-1", "0xhash", `{"amount":"100"}`)
	if err != nil {
		t.Fatalf("InsertTask failed: %v", err)
	}

	// Commit fails
	mock.ExpectCommit().WillReturnError(errors.New("commit failed"))

	err = tx.Commit()
	if err == nil {
		t.Fatal("Expected commit to fail")
	}
}

// TestTaskRepository_RetryLogic tests retry logic with TransactionManager
func TestTaskRepositoryRetryLogicWithTransactionManager(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewDefaultTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	// First attempt fails with retryable error
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO test_table").WillReturnError(errors.New("deadlock"))
	mock.ExpectRollback()

	// Second attempt succeeds
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO test_table").WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	opts := &TransactionOptions{
		MaxRetries: 2,
		RetryDelay: 1 * time.Millisecond, // Short delay for testing
	}

	err = tm.WithTransaction(context.Background(), opts, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO test_table VALUES (1)")
		if err != nil {
			return WrapDatabaseError("insert", "test_table", err)
		}
		return nil
	})

	if err != nil {
		t.Errorf("WithTransaction failed after retry: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}

	// Verify retry was recorded in metrics
	stats := metrics.GetTransactionStats("transaction")
	if stats.RetryCount == 0 {
		t.Error("Expected retry count to be recorded in metrics")
	}
}

// TestTaskRepositoryRetryLogicMaxRetriesExceeded tests behavior when max retries are exceeded
func TestTaskRepositoryRetryLogicMaxRetriesExceeded(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewDefaultTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	// All attempts fail with retryable error
	for i := 0; i <= 2; i++ { // MaxRetries + 1
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO test_table").WillReturnError(errors.New("connection refused"))
		mock.ExpectRollback()
	}

	opts := &TransactionOptions{
		MaxRetries: 2,
		RetryDelay: 1 * time.Millisecond,
	}

	err = tm.WithTransaction(context.Background(), opts, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO test_table VALUES (1)")
		if err != nil {
			return WrapDatabaseError("insert", "test_table", err)
		}
		return nil
	})

	if err == nil {
		t.Fatal("Expected WithTransaction to fail after max retries")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

// TestTaskRepositoryRetryLogicNonRetryableError tests that non-retryable errors are not retried
func TestTaskRepositoryRetryLogicNonRetryableError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	metrics := NewDefaultTransactionMetrics()
	tm := NewTransactionManager(db, metrics)

	// Only one attempt should be made for non-retryable error
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO test_table").WillReturnError(errors.New("syntax error near 'INSERT'"))
	mock.ExpectRollback()

	opts := &TransactionOptions{
		MaxRetries: 2,
		RetryDelay: 1 * time.Millisecond,
	}

	err = tm.WithTransaction(context.Background(), opts, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO test_table VALUES (1)")
		if err != nil {
			return WrapDatabaseError("insert", "test_table", err)
		}
		return nil
	})

	if err == nil {
		t.Fatal("Expected WithTransaction to fail immediately for non-retryable error")
	}

	// Verify it's a permanent error
	repoErr, ok := err.(*RepositoryError)
	if !ok {
		t.Fatalf("Expected RepositoryError, got %T", err)
	}
	if repoErr.Category != ErrorCategoryPermanent {
		t.Errorf("Category = %v, want %v", repoErr.Category, ErrorCategoryPermanent)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sqlmock expectations not met: %v", err)
	}
}

// TestTaskRepositoryContextTimeout tests behavior when context times out
func TestTaskRepositoryContextTimeout(t *testing.T) {
	repo, _, cleanup := setupTaskRepo(t)
	defer cleanup()

	// Create a context that times out immediately
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Wait for context to timeout
	time.Sleep(2 * time.Millisecond)

	_, err := repo.FetchReadyTasks(ctx, 10)
	if err == nil {
		t.Fatal("Expected FetchReadyTasks to fail due to context timeout")
	}

	// The exact error depends on the database driver, but it should be context-related
	if err != context.DeadlineExceeded && !errors.Is(err, context.DeadlineExceeded) {
		// Some drivers wrap the context error, so we check if it contains the context error
		if repoErr, ok := err.(*RepositoryError); ok {
			if repoErr.Category != ErrorCategoryTimeout {
				t.Errorf("Expected timeout error category, got %v", repoErr.Category)
			}
		}
	}
}

// TestTaskRepositoryConcurrentAccess tests concurrent access to repository methods
func TestTaskRepositoryConcurrentAccess(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	// Set up expectations for concurrent calls
	for i := 0; i < 5; i++ {
		rows := sqlmock.NewRows([]string{
			"syncer_task_id", "tx_type", "tx_uuid", "tx_message", "tx_variables",
			"tx_network", "tx_currency", "raw_tx_hex", "reg_date", "lease_expires_at",
			"retry_count", "version", "created_at", "updated_at", "task_payload",
			"tx_from", "applied_at", "last_error", "last_tried_at",
		})

		mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE task_status = \\?").
			WithArgs(models.StatusReady, 10).
			WillReturnRows(rows)
	}

	// Launch concurrent goroutines
	done := make(chan error, 5)
	for i := 0; i < 5; i++ {
		go func() {
			_, err := repo.FetchReadyTasks(context.Background(), 10)
			done <- err
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 5; i++ {
		if err := <-done; err != nil {
			t.Errorf("Concurrent FetchReadyTasks failed: %v", err)
		}
	}
}

// TestTaskRepositoryLargeDataHandling tests handling of large data sets
func TestTaskRepositoryLargeDataHandling(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	// Create a large number of mock rows
	rows := sqlmock.NewRows([]string{
		"syncer_task_id", "tx_type", "tx_uuid", "tx_message", "tx_variables",
		"tx_network", "tx_currency", "raw_tx_hex", "reg_date", "lease_expires_at",
		"retry_count", "version", "created_at", "updated_at", "task_payload",
		"tx_from", "applied_at", "last_error", "last_tried_at",
	})

	// Add 1000 mock rows
	for i := 0; i < 1000; i++ {
		rows.AddRow(
			uint64(i+1), uint8(1), "uuid-"+string(rune(i)), sql.NullString{String: "0xhash", Valid: true}, `{"amount":"100"}`,
			"ethereum", "ETH", sql.NullString{}, sql.NullTime{}, sql.NullTime{},
			0, 1, time.Now(), time.Now(), sql.NullString{},
			sql.NullString{}, sql.NullTime{}, sql.NullString{}, sql.NullTime{},
		)
	}

	mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE task_status = \\?").
		WithArgs(models.StatusReady, 1000).
		WillReturnRows(rows)

	tasks, err := repo.FetchReadyTasks(context.Background(), 1000)
	if err != nil {
		t.Fatalf("FetchReadyTasks failed with large dataset: %v", err)
	}

	if len(tasks) != 1000 {
		t.Errorf("Expected 1000 tasks, got %d", len(tasks))
	}
}

// TestTaskRepositoryInvalidJSONHandling tests handling of invalid JSON in tx_variables
func TestTaskRepositoryInvalidJSONHandling(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	rows := sqlmock.NewRows([]string{
		"syncer_task_id", "tx_type", "tx_uuid", "tx_message", "tx_variables",
		"tx_network", "tx_currency", "raw_tx_hex", "reg_date", "lease_expires_at",
		"retry_count", "version", "created_at", "updated_at", "task_payload",
		"tx_from", "applied_at", "last_error", "last_tried_at",
	}).AddRow(
		uint64(1), uint8(1), "uuid-1", sql.NullString{String: "0xhash", Valid: true}, `{"invalid": json}`, // Invalid JSON
		"ethereum", "ETH", sql.NullString{}, sql.NullTime{}, sql.NullTime{},
		0, 1, time.Now(), time.Now(), sql.NullString{},
		sql.NullString{}, sql.NullTime{}, sql.NullString{}, sql.NullTime{},
	)

	mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE task_status = \\?").
		WithArgs(models.StatusReady, 10).
		WillReturnRows(rows)

	_, err := repo.FetchReadyTasks(context.Background(), 10)
	if err == nil {
		t.Fatal("Expected FetchReadyTasks to fail with invalid JSON")
	}

	// Should be a validation error
	repoErr, ok := err.(*RepositoryError)
	if !ok {
		t.Fatalf("Expected RepositoryError, got %T", err)
	}
	if repoErr.Category != ErrorCategoryValidation {
		t.Errorf("Category = %v, want %v", repoErr.Category, ErrorCategoryValidation)
	}
	if repoErr.Operation != "parse_tx_variables" {
		t.Errorf("Operation = %v, want parse_tx_variables", repoErr.Operation)
	}
}
