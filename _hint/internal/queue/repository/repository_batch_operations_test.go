package repository

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"fm-go-rpc/internal/queue/models"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestTaskRepository_BatchOperations tests batch operations with various scenarios
// Note: RequeueFailedTasks uses TransactionManager internally, so we test the empty case
// and focus on other batch operations that can be tested more directly

func TestTaskRepositoryRequeueFailedTasksEmptyList(t *testing.T) {
	repo, _, cleanup := setupTaskRepo(t)
	defer cleanup()

	// Should not execute any SQL for empty list
	err := repo.RequeueFailedTasks(context.Background(), []uint64{})
	if err != nil {
		t.Fatalf("RequeueFailedTasks failed for empty list: %v", err)
	}
}

// Note: RequeueAllFailedTasks uses TransactionManager internally,
// so we focus on testing the empty case and other operations

// Note: RequeueAllFailedTasks uses TransactionManager internally,
// so we focus on testing other batch operations that can be mocked more easily

func TestTaskRepository_RequeueTaskWithDelay_Success(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("UPDATE test_db.syncer_task SET task_status = \\?, reg_date = DATE_ADD\\(NOW\\(\\), INTERVAL \\? SECOND\\), updated_at = NOW\\(\\) WHERE tx_uuid = \\?").
		WithArgs(models.StatusReady, 300, "uuid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.RequeueTaskWithDelay(context.Background(), tx, "uuid-1", 300)
	if err != nil {
		t.Fatalf("RequeueTaskWithDelay failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositoryRequeueTaskWithDelayTaskNotFound(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("UPDATE test_db.syncer_task SET task_status = \\?, reg_date = DATE_ADD\\(NOW\\(\\), INTERVAL \\? SECOND\\), updated_at = NOW\\(\\) WHERE tx_uuid = \\?").
		WithArgs(models.StatusReady, 300, "nonexistent-uuid").
		WillReturnResult(sqlmock.NewResult(0, 0)) // No rows affected
	mock.ExpectRollback()

	err = repo.RequeueTaskWithDelay(context.Background(), tx, "nonexistent-uuid", 300)
	if err == nil {
		t.Fatal("Expected RequeueTaskWithDelay to fail for nonexistent UUID")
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

func TestTaskRepositoryUpdateTaskBlocksSuccess(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("UPDATE test_db.syncer_task SET included_block = \\?, confirmation_block = \\?, updated_at = NOW\\(\\) WHERE tx_uuid = \\?").
		WithArgs(uint64(12345), uint64(12357), "uuid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.UpdateTaskBlocks(context.Background(), tx, "uuid-1", 12345, 12357)
	if err != nil {
		t.Fatalf("UpdateTaskBlocks failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositorySetTxSentWithRawHex(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	rawHex := "0x1234567890abcdef"
	mock.ExpectExec("UPDATE test_db.syncer_task SET tx_message = \\?, raw_tx_hex = \\?, updated_at = NOW\\(\\) WHERE tx_uuid = \\?").
		WithArgs("0xhash123", rawHex, "uuid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.SetTxSent(context.Background(), tx, "uuid-1", "0xhash123", &rawHex)
	if err != nil {
		t.Fatalf("SetTxSent failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositorySetTxSentWithoutRawHex(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("UPDATE test_db.syncer_task SET tx_message = \\?, updated_at = NOW\\(\\) WHERE tx_uuid = \\?").
		WithArgs("0xhash123", "uuid-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.SetTxSent(context.Background(), tx, "uuid-1", "0xhash123", nil)
	if err != nil {
		t.Fatalf("SetTxSent failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositoryDeleteTaskByMessageSuccess(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("DELETE FROM test_db.syncer_task WHERE tx_message = \\?").
		WithArgs("0xhash123").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err = repo.DeleteTaskByMessage(context.Background(), tx, "0xhash123")
	if err != nil {
		t.Fatalf("DeleteTaskByMessage failed: %v", err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
}

func TestTaskRepositoryDeleteTaskByMessageNotFound(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	tx, err := repo.BeginTx(context.Background())
	if err != nil {
		t.Fatalf("BeginTx failed: %v", err)
	}

	mock.ExpectExec("DELETE FROM test_db.syncer_task WHERE tx_message = \\?").
		WithArgs("0xnonexistent").
		WillReturnResult(sqlmock.NewResult(0, 0)) // No rows affected
	mock.ExpectRollback()

	err = repo.DeleteTaskByMessage(context.Background(), tx, "0xnonexistent")
	if err == nil {
		t.Fatal("Expected DeleteTaskByMessage to fail for nonexistent hash")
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

func TestTaskRepositoryFetchWaitConfirmTasksSuccess(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	expectedTasks := []models.ExtendedSyncerTask{
		{
			SyncerTask: models.SyncerTask{
				Id:          1,
				TxUuid:      "uuid-1",
				TxType:      1,
				TxNetwork:   "ethereum",
				TxCurrency:  "ETH",
				TxVariables: map[string]interface{}{"amount": "100"},
				TaskStatus:  models.StatusWaitConfirm,
			},
			ReceiptBlock:      &[]uint64{12345}[0],
			ConfirmationBlock: &[]uint64{12357}[0],
		},
	}

	rows := sqlmock.NewRows([]string{
		"syncer_task_id", "tx_type", "tx_uuid", "tx_message", "tx_variables",
		"tx_network", "tx_currency", "raw_tx_hex", "reg_date", "lease_expires_at",
		"retry_count", "version", "created_at", "updated_at", "task_payload",
		"tx_from", "applied_at", "last_error", "last_tried_at",
		"included_block", "confirmation_block",
	})

	for _, task := range expectedTasks {
		txVarsJSON, _ := json.Marshal(task.TxVariables)
		rows.AddRow(
			task.Id, task.TxType, task.TxUuid, task.TxMessage, string(txVarsJSON),
			task.TxNetwork, task.TxCurrency, task.RawTxHex, task.NextRunAt, task.LeaseExpiresAt,
			task.RetryCount, task.Version, time.Now(), time.Now(), task.TaskPayload,
			task.TxFrom, task.AppliedAt, task.LastError, task.LastTriedAt,
			*task.ReceiptBlock, *task.ConfirmationBlock,
		)
	}

	mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE task_status = \\?").
		WithArgs(models.StatusWaitConfirm, 10).
		WillReturnRows(rows)

	tasks, err := repo.FetchWaitConfirmTasks(context.Background(), 10)
	if err != nil {
		t.Fatalf("FetchWaitConfirmTasks failed: %v", err)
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
		if *task.ReceiptBlock != *expected.ReceiptBlock {
			t.Errorf("Task %d: ReceiptBlock = %v, want %v", i, *task.ReceiptBlock, *expected.ReceiptBlock)
		}
		if *task.ConfirmationBlock != *expected.ConfirmationBlock {
			t.Errorf("Task %d: ConfirmationBlock = %v, want %v", i, *task.ConfirmationBlock, *expected.ConfirmationBlock)
		}
	}
}

func TestTaskRepositoryFetchUnfinalizedForHydrationSuccess(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	expectedTasks := []models.ExtendedSyncerTask{
		{
			SyncerTask: models.SyncerTask{
				Id:          1,
				TxUuid:      "uuid-1",
				TxType:      1,
				TxNetwork:   "ethereum",
				TxCurrency:  "ETH",
				TxVariables: map[string]interface{}{"amount": "100"},
			},
			ReceiptBlock:      &[]uint64{12345}[0],
			ConfirmationBlock: &[]uint64{12357}[0],
		},
	}

	rows := sqlmock.NewRows([]string{
		"syncer_task_id", "tx_type", "tx_uuid", "tx_message", "tx_variables",
		"tx_network", "tx_currency", "raw_tx_hex", "reg_date", "lease_expires_at",
		"retry_count", "version", "created_at", "updated_at", "task_payload",
		"tx_from", "applied_at", "last_error", "last_tried_at",
		"included_block", "confirmation_block",
	})

	for _, task := range expectedTasks {
		txVarsJSON, _ := json.Marshal(task.TxVariables)
		rows.AddRow(
			task.Id, task.TxType, task.TxUuid, task.TxMessage, string(txVarsJSON),
			task.TxNetwork, task.TxCurrency, task.RawTxHex, task.NextRunAt, task.LeaseExpiresAt,
			task.RetryCount, task.Version, time.Now(), time.Now(), task.TaskPayload,
			task.TxFrom, task.AppliedAt, task.LastError, task.LastTriedAt,
			*task.ReceiptBlock, *task.ConfirmationBlock,
		)
	}

	mock.ExpectQuery("SELECT .* FROM test_db.syncer_task WHERE task_status IN \\(\\?, \\?\\)").
		WithArgs(models.StatusWaitConfirm, models.StatusWatching, 10).
		WillReturnRows(rows)

	tasks, err := repo.FetchUnfinalizedForHydration(context.Background(), 10)
	if err != nil {
		t.Fatalf("FetchUnfinalizedForHydration failed: %v", err)
	}

	if len(tasks) != len(expectedTasks) {
		t.Errorf("Expected %d tasks, got %d", len(expectedTasks), len(tasks))
	}
}

func TestTaskRepositoryGetFailedTasksWithPagination(t *testing.T) {
	repo, mock, cleanup := setupTaskRepo(t)
	defer cleanup()

	expectedTasks := []models.SyncerFailedTask{
		{
			ID:          1,
			TxUuid:      "uuid-1",
			TxNetwork:   "ethereum",
			TxCurrency:  "ETH",
			TxType:      1,
			TxMessage:   "0xhash1",
			TxVariables: map[string]interface{}{"amount": "100"},
			Reason:      "execution failed",
			CreatedAt:   "2023-01-01 12:00:00",
		},
		{
			ID:          2,
			TxUuid:      "uuid-2",
			TxNetwork:   "filecoin",
			TxCurrency:  "FIL",
			TxType:      2,
			TxMessage:   "bafy123",
			TxVariables: map[string]interface{}{"recipient": "f1abc"},
			Reason:      "insufficient funds",
			CreatedAt:   "2023-01-01 11:00:00",
		},
	}

	rows := sqlmock.NewRows([]string{
		"id", "tx_uuid", "tx_network", "tx_currency", "tx_type", "tx_message", "tx_variables", "reason", "created_at",
	})

	for _, task := range expectedTasks {
		txVarsJSON, _ := json.Marshal(task.TxVariables)
		rows.AddRow(
			task.ID, task.TxUuid, task.TxNetwork, task.TxCurrency, task.TxType,
			task.TxMessage, string(txVarsJSON), task.Reason, task.CreatedAt,
		)
	}

	mock.ExpectQuery("SELECT id, tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables, reason, created_at FROM syncer_failed_task ORDER BY created_at DESC LIMIT \\? OFFSET \\?").
		WithArgs(10, 0).
		WillReturnRows(rows)

	tasks, err := repo.GetFailedTasks(context.Background(), 10, 0)
	if err != nil {
		t.Fatalf("GetFailedTasks failed: %v", err)
	}

	if len(tasks) != len(expectedTasks) {
		t.Errorf("Expected %d tasks, got %d", len(expectedTasks), len(tasks))
	}

	for i, task := range tasks {
		expected := expectedTasks[i]
		if task.ID != expected.ID {
			t.Errorf("Task %d: ID = %v, want %v", i, task.ID, expected.ID)
		}
		if task.TxUuid != expected.TxUuid {
			t.Errorf("Task %d: TxUuid = %v, want %v", i, task.TxUuid, expected.TxUuid)
		}
		if task.Reason != expected.Reason {
			t.Errorf("Task %d: Reason = %v, want %v", i, task.Reason, expected.Reason)
		}
	}
}
