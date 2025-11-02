// Package queue provides the core task processing infrastructure for blockchain operations.
//
// # Overview
//
// The queue package implements a robust, scalable task processing system designed
// specifically for blockchain transaction management. It provides reliable execution
// of cryptocurrency transactions across multiple blockchain networks with comprehensive
// error handling, retry logic, and monitoring capabilities.
//
// # Architecture
//
// The package is organized into several key components:
//
//   - core: Enhanced task workers with state machine management
//   - service: Business logic layer for task orchestration
//   - repository: Data access layer with standardized interfaces
//   - models: Data structures and domain objects
//
// # Task Lifecycle
//
// Tasks progress through a well-defined state machine:
//
//	READY → PENDING → WAIT_CONFIRM → DONE
//	   ↓       ↓           ↓
//	FAILED  FAILED     FAILED
//
// Each state represents a specific phase in the blockchain transaction lifecycle:
//
//   - READY: Task is ready for transaction broadcasting
//   - PENDING: Transaction broadcasted, waiting for inclusion
//   - WAIT_CONFIRM: Transaction included, waiting for confirmations
//   - DONE: Transaction fully confirmed and finalized
//   - FAILED: Task permanently failed after exhausting retries
//
// # Key Features
//
// ## Enhanced Task Workers
//
// The enhanced task worker system provides:
//   - Explicit state machine validation
//   - Configurable retry policies with exponential backoff
//   - Address gate integration for transaction serialization
//   - Comprehensive metrics collection
//   - Graceful shutdown and health checking
//
// ## Error Handling
//
// Sophisticated error classification system:
//   - Retryable vs permanent error detection
//   - Network-specific error handling
//   - Exponential backoff with jitter
//   - Maximum retry limits
//   - Detailed error logging and metrics
//
// ## Address Gate System
//
// Prevents concurrent transactions from the same address:
//   - Per-network, per-address locking
//   - Timeout-based lock acquisition
//   - Deadlock prevention
//   - Lock contention monitoring
//
// ## Monitoring and Observability
//
// Comprehensive monitoring capabilities:
//   - Task processing metrics (duration, success rate, queue depth)
//   - Worker performance tracking
//   - Error rate monitoring by category
//   - Database operation metrics
//   - Structured logging with correlation IDs
//
// # Usage Example
//
//	// Create enhanced task worker
//	config := core.DefaultEnhancedTaskWorkerConfig(1)
//	worker := core.NewEnhancedTaskWorker(
//		config,
//		db,
//		executor,
//		addressGate,
//		taskService,
//	)
//
//	// Start processing tasks
//	ctx := context.Background()
//	taskChannel := make(chan queue_models.SyncerTask, 100)
//	worker.Start(ctx, taskChannel)
//
//	// Monitor worker health
//	if err := worker.HealthCheck(); err != nil {
//		log.Printf("Worker unhealthy: %v", err)
//	}
//
//	// Graceful shutdown
//	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
//	defer cancel()
//	worker.Shutdown(shutdownCtx)
//
// # Configuration
//
// The queue system supports extensive configuration:
//
//   - Worker pool size and behavior
//   - Retry policies and backoff strategies
//   - Address gate timeouts and queue depths
//   - Metrics collection and reporting
//   - Database connection pooling
//   - Logging levels and formats
//
// # Thread Safety
//
// All components in the queue package are designed for concurrent use:
//   - Workers can process tasks concurrently
//   - Repository operations are thread-safe
//   - Address gates handle concurrent lock requests
//   - Metrics collection is atomic and lock-free
//
// # Performance Considerations
//
// The queue system is optimized for high throughput:
//   - Efficient database connection pooling
//   - Minimal lock contention
//   - Batched database operations where possible
//   - Asynchronous metrics collection
//   - Memory-efficient task processing
//
// # Error Recovery
//
// Robust error recovery mechanisms:
//   - Automatic task requeuing for transient failures
//   - Dead letter queue for permanently failed tasks
//   - Worker restart on panic conditions
//   - Database connection recovery
//   - Graceful degradation under load
package queue
