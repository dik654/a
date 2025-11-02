package core

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
)

// TaskState represents the current state of a task in the blockchain transaction lifecycle
type TaskState int

const (
	StateReady       TaskState = 0  // Task is ready for blockchain broadcast
	StatePending     TaskState = 1  // Transaction broadcasted, waiting for inclusion
	StateWaitConfirm TaskState = 2  // Transaction included, waiting for confirmation
	StateWatching    TaskState = 3  // Block listener registered, monitoring confirmations
	StateDone        TaskState = 4  // Transaction confirmed and finalized
	StateFailed      TaskState = -1 // Task failed permanently
)

// String returns the string representation of the task state
func (s TaskState) String() string {
	switch s {
	case StateReady:
		return "READY"
	case StatePending:
		return "PENDING"
	case StateWaitConfirm:
		return "WAIT_CONFIRM"
	case StateWatching:
		return "WATCHING"
	case StateDone:
		return "DONE"
	case StateFailed:
		return "FAILED"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", int(s))
	}
}

// TaskStateTransition represents a state transition with metadata
type TaskStateTransition struct {
	FromState    TaskState
	ToState      TaskState
	TxHash       string
	RawTxHex     *string
	FromAddress  string
	ReceiptBlock *uint64
	ConfirmBlock *uint64
	Error        error
	Timestamp    time.Time
}

// TaskStateMachine manages state transitions for blockchain tasks
type TaskStateMachine struct {
	db *sql.DB
}

// NewTaskStateMachine creates a new task state machine
func NewTaskStateMachine(db *sql.DB) *TaskStateMachine {
	return &TaskStateMachine{
		db: db,
	}
}

// ValidateTransition checks if a state transition is valid
func (sm *TaskStateMachine) ValidateTransition(from, to TaskState) error {
	validTransitions := map[TaskState][]TaskState{
		StateReady:       {StatePending, StateFailed},
		StatePending:     {StateWaitConfirm, StateFailed},
		StateWaitConfirm: {StateWatching, StateDone, StateFailed},
		StateWatching:    {StateDone, StateFailed},
		StateDone:        {},           // Terminal state
		StateFailed:      {StateReady}, // Can be retried
	}

	allowed, exists := validTransitions[from]
	if !exists {
		return fmt.Errorf("invalid source state: %s", from)
	}

	for _, allowedState := range allowed {
		if allowedState == to {
			return nil
		}
	}

	return fmt.Errorf("invalid transition from %s to %s", from, to)
}

// TransitionToReady transitions a task to READY state (for retries)
func (sm *TaskStateMachine) TransitionToReady(ctx context.Context, tx *sql.Tx, taskUUID string) error {
	return sm.executeTransition(ctx, tx, TaskStateTransition{
		ToState:   StateReady,
		Timestamp: time.Now(),
	}, taskUUID)
}

// TransitionToPending transitions a task to PENDING state after successful broadcast
func (sm *TaskStateMachine) TransitionToPending(ctx context.Context, tx *sql.Tx, taskUUID string, txHash string, rawTxHex *string, fromAddr string) error {
	return sm.executeTransition(ctx, tx, TaskStateTransition{
		ToState:     StatePending,
		TxHash:      txHash,
		RawTxHex:    rawTxHex,
		FromAddress: fromAddr,
		Timestamp:   time.Now(),
	}, taskUUID)
}

// TransitionToWaitConfirm transitions a task to WAIT_CONFIRM state after inclusion
func (sm *TaskStateMachine) TransitionToWaitConfirm(ctx context.Context, tx *sql.Tx, taskUUID string, receiptBlock, confirmBlock uint64) error {
	return sm.executeTransition(ctx, tx, TaskStateTransition{
		ToState:      StateWaitConfirm,
		ReceiptBlock: &receiptBlock,
		ConfirmBlock: &confirmBlock,
		Timestamp:    time.Now(),
	}, taskUUID)
}

// TransitionToWatching transitions a task to WATCHING state when block listener is registered
func (sm *TaskStateMachine) TransitionToWatching(ctx context.Context, tx *sql.Tx, taskUUID string) error {
	return sm.executeTransition(ctx, tx, TaskStateTransition{
		ToState:   StateWatching,
		Timestamp: time.Now(),
	}, taskUUID)
}

// TransitionToDone transitions a task to DONE state after final confirmation
func (sm *TaskStateMachine) TransitionToDone(ctx context.Context, tx *sql.Tx, taskUUID string) error {
	return sm.executeTransition(ctx, tx, TaskStateTransition{
		ToState:   StateDone,
		Timestamp: time.Now(),
	}, taskUUID)
}

// TransitionToFailed transitions a task to FAILED state
func (sm *TaskStateMachine) TransitionToFailed(ctx context.Context, tx *sql.Tx, taskUUID string, err error) error {
	return sm.executeTransition(ctx, tx, TaskStateTransition{
		ToState:   StateFailed,
		Error:     err,
		Timestamp: time.Now(),
	}, taskUUID)
}

// executeTransition performs the actual state transition with validation and persistence
func (sm *TaskStateMachine) executeTransition(ctx context.Context, tx *sql.Tx, transition TaskStateTransition, taskUUID string) error {
	// Get current task state
	currentTask, err := sm.getCurrentTask(ctx, tx, taskUUID)
	if err != nil {
		return fmt.Errorf("failed to get current task state: %w", err)
	}

	currentState := TaskState(currentTask.TaskStatus)
	transition.FromState = currentState

	// Validate transition
	if err := sm.ValidateTransition(currentState, transition.ToState); err != nil {
		return fmt.Errorf("state transition validation failed: %w", err)
	}

	// Execute the transition atomically
	return sm.persistTransition(ctx, tx, transition, taskUUID, currentTask)
}

// getCurrentTask retrieves the current task from database
func (sm *TaskStateMachine) getCurrentTask(ctx context.Context, tx *sql.Tx, taskUUID string) (*queue_models.SyncerTask, error) {
	query := `
		SELECT syncer_task_id, tx_uuid, tx_type, task_status, tx_network, tx_currency,
		       tx_message, raw_tx_hex, tx_from, next_run_at, lease_expires_at, 
		       retry_count, version, created_at, updated_at, task_payload, applied_at,
		       last_error, last_tried_at
		FROM syncer_task 
		WHERE tx_uuid = $1
	`

	var task queue_models.SyncerTask
	err := tx.QueryRowContext(ctx, query, taskUUID).Scan(
		&task.Id, &task.TxUuid, &task.TxType, &task.TaskStatus,
		&task.TxNetwork, &task.TxCurrency, &task.TxMessage, &task.RawTxHex,
		&task.TxFrom, &task.NextRunAt, &task.LeaseExpiresAt,
		&task.RetryCount, &task.Version, &task.CreatedAt, &task.UpdatedAt,
		&task.TaskPayload, &task.AppliedAt, &task.LastError, &task.LastTriedAt,
	)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

// persistTransition saves the state transition to database
func (sm *TaskStateMachine) persistTransition(ctx context.Context, tx *sql.Tx, transition TaskStateTransition, taskUUID string, currentTask *queue_models.SyncerTask) error {
	// Update task status
	if err := queue_repository.UpdateTaskStatus(ctx, tx, taskUUID, int(transition.ToState)); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	// Update transaction hash and raw hex if provided
	if transition.TxHash != "" {
		if err := queue_repository.SetTxSent(ctx, tx, taskUUID, transition.TxHash, transition.RawTxHex); err != nil {
			return fmt.Errorf("failed to set transaction sent: %w", err)
		}
	}

	// Update from address if provided
	if transition.FromAddress != "" {
		query := `UPDATE syncer_task SET tx_from = $1, updated_at = $2 WHERE tx_uuid = $3`
		if _, err := tx.ExecContext(ctx, query, transition.FromAddress, transition.Timestamp, taskUUID); err != nil {
			return fmt.Errorf("failed to update from address: %w", err)
		}
	}

	// Update block information if provided
	if transition.ReceiptBlock != nil && transition.ConfirmBlock != nil {
		if err := queue_repository.UpdateTaskBlocks(ctx, tx, taskUUID, *transition.ReceiptBlock, *transition.ConfirmBlock); err != nil {
			return fmt.Errorf("failed to update task blocks: %w", err)
		}
	}

	// Update error information if failed
	if transition.ToState == StateFailed && transition.Error != nil {
		query := `UPDATE syncer_task SET last_error = $1, last_tried_at = $2, updated_at = $3 WHERE tx_uuid = $4`
		if _, err := tx.ExecContext(ctx, query, transition.Error.Error(), transition.Timestamp, transition.Timestamp, taskUUID); err != nil {
			return fmt.Errorf("failed to update error information: %w", err)
		}
	}

	// Update applied_at timestamp for DONE state
	if transition.ToState == StateDone {
		query := `UPDATE syncer_task SET applied_at = $1, updated_at = $2 WHERE tx_uuid = $3`
		if _, err := tx.ExecContext(ctx, query, transition.Timestamp, transition.Timestamp, taskUUID); err != nil {
			return fmt.Errorf("failed to update applied_at: %w", err)
		}
	}

	// Increment version for optimistic locking
	query := `UPDATE syncer_task SET version = version + 1, updated_at = $1 WHERE tx_uuid = $2`
	if _, err := tx.ExecContext(ctx, query, transition.Timestamp, taskUUID); err != nil {
		return fmt.Errorf("failed to increment version: %w", err)
	}

	return nil
}

// GetTaskState returns the current state of a task
func (sm *TaskStateMachine) GetTaskState(ctx context.Context, taskUUID string) (TaskState, error) {
	query := `SELECT task_status FROM syncer_task WHERE tx_uuid = $1`

	var status int
	err := sm.db.QueryRowContext(ctx, query, taskUUID).Scan(&status)
	if err != nil {
		return StateReady, fmt.Errorf("failed to get task state: %w", err)
	}

	return TaskState(status), nil
}

// IsTerminalState checks if a state is terminal (no further transitions expected)
func (sm *TaskStateMachine) IsTerminalState(state TaskState) bool {
	return state == StateDone || state == StateFailed
}

// GetValidNextStates returns the valid next states for a given state
func (sm *TaskStateMachine) GetValidNextStates(state TaskState) []TaskState {
	validTransitions := map[TaskState][]TaskState{
		StateReady:       {StatePending, StateFailed},
		StatePending:     {StateWaitConfirm, StateFailed},
		StateWaitConfirm: {StateWatching, StateDone, StateFailed},
		StateWatching:    {StateDone, StateFailed},
		StateDone:        {},
		StateFailed:      {StateReady},
	}

	return validTransitions[state]
}
