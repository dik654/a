package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"fm-go-rpc/internal/queue/models"

	"github.com/DATA-DOG/go-sqlmock"
)

func setupTaskRepo(t *testing.T) (TaskRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}

	repo := NewTaskRepository(db, "test_db", NewNoOpTransactionMetrics())

	cleanup := func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("sqlmock expectations: %v", err)
		}
		_ = db.Close()
	}

	return repo, mock, cleanup
}

func TestTaskRepositoryFetchReadyTasks(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	expectedTasks := []models.SyncerTask{
		{
			Id:          1,
			TxUuid:      "uuid-1",
			TxType:      1,
			TxNetwork:   "ethereum",
			TxCurrency:  "ETH",
			TxVariables: map[string]interface{}{"amount": "100"},
			TaskStatus:  models.StatusReady,
		},
		{
			Id:          2,
			TxUuid:      "uuid-2",
			TxType:      2,
			TxNetwork:   "filecoin",
			TxCurrency:  "FIL",
			TxVariables: map[string]interface{}{"recipient": "f1abc"},
			TaskStatus:  models.StatusReady,
		},
	}

	rows := sqlmock.NewRows([]string{
		"syncer_task_id", "tx_type", "tx_uuid", "tx_message", "tx_variables",
		"tx_network", "tx_currency", "raw_tx_hex", "reg_date", "lease_expires_at",
		"retry_count", "version", "created_at", "updated_at", "task_payload",
		"tx_from", "applied_at", "last_error", "last_tried_at",
	})

	for _, task := range expectedTasks {
		txVarsJSON, _ := json.Marshal(task.TxVariables)
		rows.AddRow(
			task.Id, task.TxType, task.TxUuid, task.TxMessage, string(txVarsJSON),
			task.TxNetwork, task.TxCurrency, task.RawTxHex, task.NextRunAt, task.LeaseExpiresAt,
			task.RetryCount, task.Version, time.Now(), time.Now(), task.TaskPayload,
			task.TxFrom, task.AppliedAt, task.LastError, task.LastTriedAt,
		)
	}

	mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE task_status = \\? AND \\(reg_date IS NULL OR reg_date <= NOW\\(\\)\\)").
		WithArgs(models.StatusReady, 10).
		WillReturnRows(rows)

	tasks, err := repo.FetchReadyTasks(context.Background(), 10)
	if err != nil {
		t.Fatalf("FetchReadyTasks failed: %v", err)
	}

	if len(tasks) != len(expectedTasks) {
		t.Errorf("Expected %d tasks, got %d", len(expectedTasks), len(tasks))
	}

	for i, task := range tasks {
		expected := expectedTasks[i]
		if task.Id != expected.Id {
			t.Errorf("Task %d: Id = %v, want %v", i, task.Id, expected.Id)
		}
		if task.TxUuid != expected.TxUuid {
			t.Errorf("Task %d: TxUuid = %v, want %v", i, task.TxUuid, expected.TxUuid)
		}
		if task.TxNetwork != expected.TxNetwork {
			t.Errorf("Task %d: TxNetwork = %v, want %v", i, task.TxNetwork, expected.TxNetwork)
		}
	}
}

func TestTaskRepositoryGetTaskByUUID(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	expectedTask := models.SyncerTask{
		Id:          1,
		TxUuid:      "uuid-1",
		TxType:      1,
		TxNetwork:   "ethereum",
		TxCurrency:  "ETH",
		TxVariables: map[string]interface{}{"amount": "100"},
		TaskStatus:  models.StatusReady,
	}

	txVarsJSON, _ := json.Marshal(expectedTask.TxVariables)
	row := sqlmock.NewRows([]string{
		"syncer_task_id", "tx_type", "tx_uuid", "tx_message", "tx_variables",
		"tx_network", "tx_currency", "raw_tx_hex", "reg_date", "lease_expires_at",
		"retry_count", "version", "created_at", "updated_at", "task_payload",
		"tx_from", "applied_at", "last_error", "last_tried_at", "task_status",
	}).AddRow(
		expectedTask.Id, expectedTask.TxType, expectedTask.TxUuid, expectedTask.TxMessage, string(txVarsJSON),
		expectedTask.TxNetwork, expectedTask.TxCurrency, expectedTask.RawTxHex, expectedTask.NextRunAt, expectedTask.LeaseExpiresAt,
		expectedTask.RetryCount, expectedTask.Version, time.Now(), time.Now(), expectedTask.TaskPayload,
		expectedTask.TxFrom, expectedTask.AppliedAt, expectedTask.LastError, expectedTask.LastTriedAt, expectedTask.TaskStatus,
	)

	mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE tx_uuid = \\?").
		WithArgs("uuid-1").
		WillReturnRows(row)

	task, err := repo.GetTaskByUUID(context.Background(), "uuid-1")
	if err != nil {
		t.Fatalf("GetTaskByUUID failed: %v", err)
	}

	if task.Id != expectedTask.Id {
		t.Errorf("Id = %v, want %v", task.Id, expectedTask.Id)
	}
	if task.TxUuid != expectedTask.TxUuid {
		t.Errorf("TxUuid = %v, want %v", task.TxUuid, expectedTask.TxUuid)
	}
	if task.TxNetwork != expectedTask.TxNetwork {
		t.Errorf("TxNetwork = %v, want %v", task.TxNetwork, expectedTask.TxNetwork)
	}
}

func TestTaskRepositoryGetTaskByUUIDNotFound(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE tx_uuid = \\?").
		WithArgs("nonexistent-uuid").
		WillReturnError(sql.ErrNoRows)

	task, err := repo.GetTaskByUUID(context.Background(), "nonexistent-uuid")
	if err == nil {
		t.Fatal("Expected GetTaskByUUID to fail for nonexistent UUID")
	}
	if task != nil {
		t.Error("Expected task to be nil for nonexistent UUID")
	}

	// Check that it's a validation error
	if repoErr, ok := err.(*RepositoryError); ok {
		if repoErr.Category != ErrorCategoryValidation {
			t.Errorf("Expected validation error, got %v", repoErr.Category)
		}
	} else {
		t.Error("Expected RepositoryError")
	}
}

func TestTaskRepositoryInsertTask(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("INSERT INTO test_db.syncer_task").
		WithArgs(uint8(1), "ethereum", "ETH", "uuid-1", "0xhash", `{"amount":"100"}`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.InsertTask(context.Background(), tx, 1, "ethereum", "ETH", "uuid-1", "0xhash", `{"amount":"100"}`)
	if err != nil {
		t.Fatalf("InsertTask failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositoryUpdateTaskStatus(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("UPDATE test_db.syncer_task SET task_status = \\?, updated_at = NOW\\(\\) WHERE tx_uuid = \\?").
		WithArgs(models.StatusPending, "uuid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.UpdateTaskStatus(context.Background(), tx, "uuid-1", models.StatusPending)
	if err != nil {
		t.Fatalf("UpdateTaskStatus failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositoryUpdateTaskStatusNotFound(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("UPDATE test_db.syncer_task SET task_status = \\?, updated_at = NOW\\(\\) WHERE tx_uuid = \\?").
		WithArgs(models.StatusPending, "nonexistent-uuid").
		WillReturnResult(sqlmock.NewResult(0, 0)) // No rows affected
	mock.ExpectRollback()

	err = repo.UpdateTaskStatus(context.Background(), tx, "nonexistent-uuid", models.StatusPending)
	if err == nil {
		t.Fatal("Expected UpdateTaskStatus to fail for nonexistent UUID")
	}

	// Check that it's a validation error
	if repoErr, ok := err.(*RepositoryError); ok {
		if repoErr.Category != ErrorCategoryValidation {
			t.Errorf("Expected validation error, got %v", repoErr.Category)
		}
	} else {
		t.Error("Expected RepositoryError")
	}

	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}
}

func TestTaskRepositoryDeleteTask(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("DELETE FROM test_db.syncer_task WHERE tx_uuid = \\?").
		WithArgs("uuid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.DeleteTask(context.Background(), tx, "uuid-1")
	if err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositoryInsertFailedTask(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	task := models.SyncerTask{
		TxUuid:      "uuid-1",
		TxNetwork:   "ethereum",
		TxCurrency:  "ETH",
		TxType:      1,
		TxMessage:   sql.NullString{String: "0xhash", Valid: true},
		TxVariables: map[string]interface{}{"amount": "100"},
	}

	txVarsJSON, _ := json.Marshal(task.TxVariables)
	mock.ExpectExec("INSERT INTO syncer_failed_task").
		WithArgs("uuid-1", "ethereum", "ETH", uint8(1), task.TxMessage, txVarsJSON, "test failure").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.InsertFailedTask(context.Background(), tx, task, "test failure")
	if err != nil {
		t.Fatalf("InsertFailedTask failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositoryMarkTasksWatching(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	taskIDs := []uint64{1, 2, 3}

	mock.ExpectExec("UPDATE test_db.syncer_task SET task_status = \\? WHERE syncer_task_id IN \\(\\?,\\?,\\?\\)").
		WithArgs(models.StatusWatching, uint64(1), uint64(2), uint64(3)).
		WillReturnResult(sqlmock.NewResult(0, 3))

	err := repo.MarkTasksWatching(context.Background(), taskIDs)
	if err != nil {
		t.Fatalf("MarkTasksWatching failed: %v", err)
	}
}

func TestTaskRepositoryMarkTasksWatchingEmptyList(t *testing.T) {
	repo, _, cleanup := setupTaskRepo(t)
	defer cleanup()

	// Should not execute any SQL for empty list
	err := repo.MarkTasksWatching(context.Background(), []uint64{})
	if err != nil {
		t.Fatalf("MarkTasksWatching failed for empty list: %v", err)
	}
}

func TestTaskRepositoryResetStalledTasks(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectExec("UPDATE test_db.syncer_task SET task_status = \\? WHERE task_status = \\? AND updated_at < NOW\\(\\) - INTERVAL \\? SECOND").
		WithArgs(models.StatusReady, models.StatusPending, 300).
		WillReturnResult(sqlmock.NewResult(0, 2))

	err := repo.ResetStalledTasks(context.Background(), 300)
	if err != nil {
		t.Fatalf("ResetStalledTasks failed: %v", err)
	}
}
