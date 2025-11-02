// Package core provides enhanced task processing capabilities for blockchain operations.
// This package implements a robust task worker system with state machine management,
// comprehensive error handling, retry logic, and performance monitoring.
//
// The enhanced task worker is designed to process blockchain transactions through
// a well-defined state machine that ensures reliable transaction lifecycle management:
//
//	READY → PENDING → WAIT_CONFIRM → DONE
//	   ↓       ↓           ↓
//	FAILED  FAILED     FAILED
//
// Key features:
// - Explicit state machine for transaction lifecycle management
// - Configurable retry policies with exponential backoff
// - Address gate integration for transaction serialization
// - Comprehensive metrics collection and monitoring
// - Graceful shutdown and health checking capabilities
// - Structured logging with correlation IDs
package core

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/logger"
	queue_models "fm-go-rpc/internal/queue/models"
	queue_service "fm-go-rpc/internal/queue/service"
)

// EnhancedTaskWorkerConfig holds configuration parameters for the enhanced task worker.
// This configuration allows fine-tuning of worker behavior, retry policies, and
// monitoring capabilities to match specific deployment requirements.
type EnhancedTaskWorkerConfig struct {
	// WorkerID is a unique identifier for this worker instance.
	// Used for logging, metrics, and debugging purposes.
	WorkerID int

	// MaxRetries defines the maximum number of retry attempts for failed tasks.
	// After exhausting retries, tasks are marked as permanently failed.
	// Recommended range: 3-10 depending on network reliability.
	MaxRetries int

	// DefaultBackoff specifies the backoff strategy for retry attempts.
	// Common strategies include exponential backoff with jitter to avoid thundering herd.
	DefaultBackoff BackoffStrategy

	// MetricsEnabled controls whether the worker collects and reports metrics.
	// Metrics include processing times, success/failure rates, and worker status.
	// Should be enabled in production for monitoring and alerting.
	MetricsEnabled bool

	// StateValidation enables strict state machine validation for task transitions.
	// When enabled, invalid state transitions are rejected with errors.
	// Recommended for production to ensure data consistency.
	StateValidation bool

	// AddressGateTimeout specifies the maximum time to wait for address gate locks.
	// Address gates prevent concurrent transactions from the same address.
	// Should be set based on expected transaction confirmation times.
	AddressGateTimeout time.Duration
}

// DefaultEnhancedTaskWorkerConfig returns a production-ready configuration with sensible defaults.
// These defaults are optimized for reliability and observability in production environments.
//
// Default values:
// - MaxRetries: 5 (balances reliability with processing speed)
// - Backoff: Exponential with 5s base, 5m max, 2.0 multiplier
// - MetricsEnabled: true (essential for production monitoring)
// - StateValidation: true (ensures data consistency)
// - AddressGateTimeout: 30s (reasonable for most blockchain networks)
func DefaultEnhancedTaskWorkerConfig(workerID int) *EnhancedTaskWorkerConfig {
	return &EnhancedTaskWorkerConfig{
		WorkerID:           workerID,
		MaxRetries:         5,
		DefaultBackoff:     NewExponentialBackoff(5*time.Second, 5*time.Minute, 2.0, 5),
		MetricsEnabled:     true,
		StateValidation:    true,
		AddressGateTimeout: 30 * time.Second,
	}
}

// EnhancedTaskWorker provides robust task processing with comprehensive error handling,
// state machine management, and performance monitoring. It represents a significant
// improvement over basic task workers by implementing:
//
// 1. Explicit State Machine: Ensures proper task lifecycle management
// 2. Intelligent Retry Logic: Classifies errors and applies appropriate retry strategies
// 3. Address Gate Integration: Prevents concurrent transactions from same address
// 4. Comprehensive Metrics: Tracks performance, success rates, and error patterns
// 5. Graceful Shutdown: Ensures in-flight tasks complete before termination
//
// The worker is designed to be long-running and handles its own lifecycle management,
// including panic recovery and resource cleanup.
type EnhancedTaskWorker struct {
	// Configuration and core components
	config       *EnhancedTaskWorkerConfig  // Worker configuration parameters
	stateMachine *TaskStateMachine          // Manages task state transitions
	retryManager *RetryManager              // Handles retry logic and error classification
	metrics      *TaskProcessingMetrics     // Collects and reports performance metrics
	addressGate  *EnhancedAddressGate       // Prevents concurrent transactions per address
	taskService  *queue_service.TaskService // Legacy task service for backward compatibility

	// External dependencies injected at creation time
	dbService database.DatabaseService // Database service for state persistence
	executor  Executor                 // Blockchain-specific transaction executor
	logger    logger.LoggerService     // Logger service for structured logging

	// Runtime state management
	isRunning    bool           // Indicates if worker is currently processing tasks
	shutdownCh   chan struct{}  // Channel for coordinating graceful shutdown
	shutdownOnce sync.Once      // Ensures shutdown logic runs only once
	wg           sync.WaitGroup // Tracks active goroutines for clean shutdown
}

// Executor interface defines the contract for blockchain-specific transaction operations.
// Implementations of this interface handle the actual blockchain interactions,
// including transaction broadcasting, gas estimation, and network-specific logic.
//
// The interface is designed to be network-agnostic, allowing the same worker
// to process tasks for different blockchain networks (Ethereum, Filecoin, etc.)
// by injecting appropriate executor implementations.
type Executor interface {
	// Preflight performs pre-execution validation and preparation.
	// It validates transaction parameters, checks balances, estimates gas,
	// and returns the from address that will be used for the transaction.
	//
	// Returns:
	// - fromAddress: The address that will sign and broadcast the transaction
	// - error: Any validation or preparation errors
	Preflight(ctx context.Context, task queue_models.SyncerTask) (fromAddress string, err error)

	// Execute broadcasts the transaction to the blockchain network.
	// This is the core operation that submits the transaction for inclusion.
	//
	// Returns:
	// - txHash: The transaction hash returned by the network
	// - rawTxHex: Optional raw transaction hex for debugging (can be nil)
	// - fromAddress: The actual address used for broadcasting
	// - error: Any execution errors
	Execute(ctx context.Context, task queue_models.SyncerTask) (txHash string, rawTxHex *string, fromAddress string, err error)

	// ConfirmBlocks returns the number of confirmations required for the given network.
	// This is used to determine when a transaction is considered finalized.
	//
	// Different networks have different confirmation requirements:
	// - Ethereum: typically 12-20 blocks
	// - Bitcoin: typically 6 blocks
	// - Filecoin: typically 900 epochs (7.5 hours)
	ConfirmBlocks(network string) (confirmations uint64, err error)
}

// NewEnhancedTaskWorker creates a new enhanced task worker
func NewEnhancedTaskWorker(
	config *EnhancedTaskWorkerConfig,
	dbService database.DatabaseService,
	executor Executor,
	addressGate *EnhancedAddressGate,
	taskService *queue_service.TaskService,
	loggerSvc logger.LoggerService,
) *EnhancedTaskWorker {
	if config == nil {
		config = DefaultEnhancedTaskWorkerConfig(0)
	}

	worker := &EnhancedTaskWorker{
		config:       config,
		stateMachine: NewTaskStateMachine(dbService.GetDB()),
		retryManager: NewRetryManager(),
		addressGate:  addressGate,
		taskService:  taskService,
		dbService:    dbService,
		executor:     executor,
		logger:       loggerSvc,
		shutdownCh:   make(chan struct{}),
	}

	if config.MetricsEnabled {
		worker.metrics = NewTaskProcessingMetrics()
	}

	return worker
}

// Start starts the enhanced task worker
func (w *EnhancedTaskWorker) Start(ctx context.Context, taskChannel <-chan queue_models.SyncerTask) {
	w.isRunning = true
	w.wg.Add(1)

	go func() {
		defer w.wg.Done()
		defer func() {
			if recovered := recover(); recovered != nil {
				w.logger.Error("Enhanced worker panic",
					fmt.Errorf("panic: %v", recovered),
					logger.Field{Key: "worker_id", Value: w.config.WorkerID},
				)
			}
		}()

		w.processTaskLoop(ctx, taskChannel)
	}()
}

// processTaskLoop is the main task processing loop
func (w *EnhancedTaskWorker) processTaskLoop(ctx context.Context, taskChannel <-chan queue_models.SyncerTask) {
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Enhanced worker context cancelled, shutting down",
				logger.Field{Key: "worker_id", Value: w.config.WorkerID},
			)
			return
		case <-w.shutdownCh:
			w.logger.Info("Enhanced worker shutdown signal received",
				logger.Field{Key: "worker_id", Value: w.config.WorkerID},
			)
			return
		case task, channelOpen := <-taskChannel:
			if !channelOpen {
				w.logger.Info("Enhanced worker task channel closed",
					logger.Field{Key: "worker_id", Value: w.config.WorkerID},
				)
				return
			}

			w.processTask(ctx, task)
		}
	}
}

// processTask processes a single task with enhanced error handling and state management.
// This is the core method that orchestrates the complete task processing lifecycle:
//
// 1. Records task start time and sets worker as active
// 2. Executes the task with retry logic and error classification
// 3. Records metrics for monitoring and alerting
// 4. Logs detailed information for debugging and audit trails
//
// The method is designed to be resilient and never panic, ensuring that
// worker failures don't bring down the entire system.
func (w *EnhancedTaskWorker) processTask(ctx context.Context, task queue_models.SyncerTask) {
	startTime := time.Now()
	taskUUID := task.TxUuid
	network := task.TxNetwork

	// Set worker as active
	if w.metrics != nil {
		w.metrics.SetWorkerActive(w.config.WorkerID, taskUUID)
	}

	w.logger.Info("Enhanced worker processing task",
		logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		logger.Field{Key: "task_uuid", Value: taskUUID},
		logger.Field{Key: "network", Value: network},
		logger.Field{Key: "status", Value: task.TaskStatus},
	)

	// Process task with error handling
	err := w.executeTaskWithRetry(ctx, task)

	// Record metrics
	duration := time.Since(startTime)
	success := err == nil

	if w.metrics != nil {
		w.metrics.RecordTaskProcessed(network, w.config.WorkerID, duration, success)
	}

	if err != nil {
		w.logger.Error("Enhanced worker task failed", err,
			logger.Field{Key: "worker_id", Value: w.config.WorkerID},
			logger.Field{Key: "task_uuid", Value: taskUUID},
		)
	} else {
		w.logger.Info("Enhanced worker task completed successfully",
			logger.Field{Key: "worker_id", Value: w.config.WorkerID},
			logger.Field{Key: "task_uuid", Value: taskUUID},
			logger.Field{Key: "duration", Value: duration},
		)
	}
}

// executeTaskWithRetry executes a task with intelligent retry logic and error classification.
// This method implements a sophisticated retry strategy that:
//
// 1. Classifies errors as retryable or permanent
// 2. Applies exponential backoff with jitter to avoid thundering herd
// 3. Records detailed metrics for each retry attempt
// 4. Respects context cancellation for graceful shutdown
// 5. Handles both transient network issues and permanent failures
//
// The retry logic is network-aware and can apply different strategies
// based on the specific blockchain network and error type.
func (w *EnhancedTaskWorker) executeTaskWithRetry(ctx context.Context, task queue_models.SyncerTask) error {
	var lastError error

	for attempt := 0; attempt < w.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Record retry
			if w.metrics != nil {
				w.metrics.RecordRetry(task.TxNetwork)
			}

			// Calculate backoff delay
			shouldRetry, delay := w.retryManager.ShouldRetry(lastError, attempt, task.TxNetwork, task.TxUuid)
			if !shouldRetry {
				break
			}

			w.logger.Info("Enhanced worker retrying task",
				logger.Field{Key: "worker_id", Value: w.config.WorkerID},
				logger.Field{Key: "task_uuid", Value: task.TxUuid},
				logger.Field{Key: "attempt", Value: attempt + 1},
				logger.Field{Key: "max_retries", Value: w.config.MaxRetries},
				logger.Field{Key: "delay", Value: delay},
			)

			// Wait for backoff delay
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}

		// Execute task
		err := w.executeTask(ctx, task)
		if err == nil {
			return nil // Success
		}

		lastError = err

		// Classify error and record metrics
		if w.metrics != nil {
			taskErr := w.retryManager.ClassifyError(err, task.TxNetwork, task.TxUuid)
			w.metrics.RecordError(task.TxNetwork, string(taskErr.Category), taskErr.Message)
		}

		// Check if error is retryable
		taskErr := w.retryManager.ClassifyError(err, task.TxNetwork, task.TxUuid)
		if !taskErr.IsRetryable() {
			w.logger.Error("Enhanced worker task failed with non-retryable error", err,
				logger.Field{Key: "worker_id", Value: w.config.WorkerID},
				logger.Field{Key: "task_uuid", Value: task.TxUuid},
			)
			break
		}
	}

	// All retries exhausted or non-retryable error
	return w.handleTaskFailure(ctx, task, lastError)
}

// executeTask executes a single task attempt based on its current state.
// This method implements the core state machine logic that determines
// the appropriate action for each task state:
//
// - READY: Broadcast transaction to blockchain network
// - PENDING: Check if transaction is included in a block
// - WAIT_CONFIRM: Monitor confirmation progress
// - WATCHING: Finalize transaction and update domain state
// - DONE: Task completed successfully (no action needed)
// - FAILED: Task permanently failed (should not be processed)
//
// Each state handler is responsible for performing the appropriate
// blockchain operations and transitioning to the next state.
func (w *EnhancedTaskWorker) executeTask(ctx context.Context, task queue_models.SyncerTask) error {
	currentState := TaskState(task.TaskStatus)

	switch currentState {
	case StateReady:
		return w.handleReadyTask(ctx, task)
	case StatePending:
		return w.handlePendingTask(ctx, task)
	case StateWaitConfirm:
		return w.handleWaitConfirmTask(ctx, task)
	case StateWatching:
		return w.handleWatchingTask(ctx, task)
	case StateDone:
		// Task already completed
		return nil
	case StateFailed:
		// Task failed, should not be processed
		return fmt.Errorf("task %s is in failed state", task.TxUuid)
	default:
		return fmt.Errorf("unknown task state: %d", task.TaskStatus)
	}
}

// handleReadyTask processes a task in READY state by broadcasting the transaction.
// This is the first step in the transaction lifecycle and involves:
//
// 1. Retrieving network-specific confirmation requirements
// 2. Performing preflight validation (balance, gas, parameters)
// 3. Acquiring address gate lock to prevent concurrent transactions
// 4. Broadcasting the transaction to the blockchain network
// 5. Transitioning to PENDING state with transaction hash
//
// The method ensures that only one transaction per address can be
// processed concurrently, preventing nonce conflicts and double-spending.
// If any step fails, the task remains in READY state for retry.
func (w *EnhancedTaskWorker) handleReadyTask(ctx context.Context, task queue_models.SyncerTask) error {
	w.logger.Info("Enhanced worker broadcasting transaction",
		logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		logger.Field{Key: "task_uuid", Value: task.TxUuid},
	)

	// Get confirmation blocks
	_, err := w.executor.ConfirmBlocks(task.TxNetwork)
	if err != nil {
		return fmt.Errorf("failed to get confirm blocks: %w", err)
	}

	// Preflight check
	fromAddress, err := w.executor.Preflight(ctx, task)
	if err != nil {
		return fmt.Errorf("preflight check failed: %w", err)
	}

	// Acquire address gate lock if needed
	var releaseLock func()
	if fromAddress != "" {
		lockRelease, err := w.addressGate.Acquire(ctx, task.TxNetwork, fromAddress)
		if err != nil {
			return fmt.Errorf("failed to acquire address gate lock: %w", err)
		}
		releaseLock = lockRelease
	}

	// Execute transaction with lock held
	var txHash string
	var rawTxHex *string
	var broadcastFromAddr string

	func() {
		if releaseLock != nil {
			defer releaseLock()
		}

		var execErr error
		txHash, rawTxHex, broadcastFromAddr, execErr = w.executor.Execute(ctx, task)
		if execErr != nil {
			err = fmt.Errorf("transaction execution failed: %w", execErr)
		}
	}()

	if err != nil {
		return err
	}

	// Transition to PENDING state
	return w.dbService.WithTx(ctx, func(tx *sql.Tx) error {
		if w.config.StateValidation {
			return w.stateMachine.TransitionToPending(ctx, tx, task.TxUuid, txHash, rawTxHex, broadcastFromAddr)
		} else {
			// Fallback to legacy method
			w.taskService.HandleTask(ctx, task, w.config.WorkerID, w.addressGate)
			return nil
		}
	})
}

// handlePendingTask processes a task in PENDING state (check inclusion)
func (w *EnhancedTaskWorker) handlePendingTask(ctx context.Context, task queue_models.SyncerTask) error {
	w.logger.Info("Enhanced worker checking inclusion",
		logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		logger.Field{Key: "task_uuid", Value: task.TxUuid},
	)

	txHash := task.TxMessage.String
	if txHash == "" {
		return fmt.Errorf("task %s has no transaction hash", task.TxUuid)
	}

	// For now, delegate to existing task service
	// In a full implementation, this would use a separate inspector interface
	w.taskService.HandleTask(ctx, task, w.config.WorkerID, w.addressGate)

	// This is a simplified implementation - in practice, you would:
	// 1. Use an inspector interface to check transaction inclusion
	// 2. Get the included block height
	// 3. Calculate confirmation block
	// 4. Transition state appropriately

	return nil
}

// handleWaitConfirmTask processes a task in WAIT_CONFIRM state (check confirmations)
func (w *EnhancedTaskWorker) handleWaitConfirmTask(ctx context.Context, task queue_models.SyncerTask) error {
	w.logger.Info("Enhanced worker checking confirmations",
		logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		logger.Field{Key: "task_uuid", Value: task.TxUuid},
	)

	// Delegate to existing task service for now
	// In a full implementation, this would check current block height vs confirmation block
	w.taskService.HandleTask(ctx, task, w.config.WorkerID, w.addressGate)
	return nil
}

// handleWatchingTask processes a task in WATCHING state (finalize)
func (w *EnhancedTaskWorker) handleWatchingTask(ctx context.Context, task queue_models.SyncerTask) error {
	w.logger.Info("Enhanced worker finalizing task",
		logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		logger.Field{Key: "task_uuid", Value: task.TxUuid},
	)

	// Delegate to existing task service for finalization
	w.taskService.HandleTask(ctx, task, w.config.WorkerID, w.addressGate)

	// Transition to DONE state
	return w.dbService.WithTx(ctx, func(tx *sql.Tx) error {
		if w.config.StateValidation {
			return w.stateMachine.TransitionToDone(ctx, tx, task.TxUuid)
		}
		return nil
	})
}

// handleTaskFailure handles permanent task failure
func (w *EnhancedTaskWorker) handleTaskFailure(ctx context.Context, task queue_models.SyncerTask, err error) error {
	w.logger.Error("Enhanced worker task permanently failed", err,
		logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		logger.Field{Key: "task_uuid", Value: task.TxUuid},
	)

	return w.dbService.WithTx(ctx, func(tx *sql.Tx) error {
		if w.config.StateValidation {
			return w.stateMachine.TransitionToFailed(ctx, tx, task.TxUuid, err)
		} else {
			// Fallback to legacy failure handling
			w.taskService.HandleTask(ctx, task, w.config.WorkerID, w.addressGate)
			return nil
		}
	})
}

// GetMetrics returns current worker metrics
func (w *EnhancedTaskWorker) GetMetrics() *TaskProcessingMetrics {
	if w.metrics == nil {
		return nil
	}
	return w.metrics.GetSnapshot()
}

// GetWorkerStatus returns current worker status
func (w *EnhancedTaskWorker) GetWorkerStatus() map[string]interface{} {
	status := map[string]interface{}{
		"worker_id":  w.config.WorkerID,
		"is_running": w.isRunning,
	}

	if w.metrics != nil {
		if workerMetric, exists := w.metrics.WorkerMetrics[w.config.WorkerID]; exists {
			status["tasks_processed"] = workerMetric.TasksProcessed
			status["tasks_succeeded"] = workerMetric.TasksSucceeded
			status["tasks_failed"] = workerMetric.TasksFailed
			status["average_time"] = workerMetric.AverageTime.String()
			status["last_activity"] = workerMetric.LastActivity
			status["current_task"] = workerMetric.CurrentTask
			status["is_active"] = workerMetric.IsActive
		}
	}

	return status
}

// Shutdown gracefully shuts down the worker
func (w *EnhancedTaskWorker) Shutdown(ctx context.Context) error {
	w.shutdownOnce.Do(func() {
		w.logger.Info("Enhanced worker shutting down",
			logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		)
		close(w.shutdownCh)
		w.isRunning = false
	})

	// Wait for worker to finish current task
	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		w.logger.Info("Enhanced worker shutdown complete",
			logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		)
		return nil
	case <-ctx.Done():
		w.logger.Warn("Enhanced worker shutdown timeout",
			logger.Field{Key: "worker_id", Value: w.config.WorkerID},
		)
		return ctx.Err()
	}
}

// HealthCheck returns the health status of the worker
func (w *EnhancedTaskWorker) HealthCheck() error {
	if !w.isRunning {
		return fmt.Errorf("worker %d is not running", w.config.WorkerID)
	}

	select {
	case <-w.shutdownCh:
		return fmt.Errorf("worker %d is shutting down", w.config.WorkerID)
	default:
	}

	return nil
}
