package monitoring

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics는 Prometheus 메트릭을 관리하는 구조체입니다.
type Metrics struct {
	// HTTP 요청 메트릭
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	HTTPRequestsInFlight *prometheus.GaugeVec

	// gRPC 요청 메트릭
	GRPCRequestsTotal    *prometheus.CounterVec
	GRPCRequestDuration  *prometheus.HistogramVec
	GRPCRequestsInFlight *prometheus.GaugeVec

	// 데이터베이스 메트릭
	DatabaseConnectionsActive *prometheus.GaugeVec
	DatabaseConnectionsIdle   *prometheus.GaugeVec
	DatabaseQueriesTotal      *prometheus.CounterVec
	DatabaseQueryDuration     *prometheus.HistogramVec

	// 큐 시스템 메트릭
	QueueTasksTotal      *prometheus.CounterVec
	QueueTasksInProgress *prometheus.GaugeVec
	QueueTasksCompleted  *prometheus.CounterVec
	QueueTasksFailed     *prometheus.CounterVec

	// 블록체인 메트릭
	BlockchainTransactionsTotal   *prometheus.CounterVec
	BlockchainTransactionDuration *prometheus.HistogramVec
	BlockchainBlocksProcessed     *prometheus.CounterVec
	BlockchainBlockProcessingTime *prometheus.HistogramVec

	// KMS 메트릭
	KMSRequestsTotal   *prometheus.CounterVec
	KMSRequestDuration *prometheus.HistogramVec
	KMSRequestsFailed  *prometheus.CounterVec

	// CodeVASP 메트릭
	CodeVASPRequestsTotal   *prometheus.CounterVec
	CodeVASPRequestDuration *prometheus.HistogramVec
	CodeVASPRequestsFailed  *prometheus.CounterVec

	// 시스템 메트릭
	SystemMemoryUsage     *prometheus.GaugeVec
	SystemCPUUsage        *prometheus.GaugeVec
	SystemGoroutines      *prometheus.GaugeVec
	SystemGCPauseDuration *prometheus.HistogramVec

	// 워커 메트릭
	WorkerCount          *prometheus.GaugeVec
	WorkerProcessingTime *prometheus.HistogramVec
	WorkerTasksProcessed *prometheus.CounterVec
	WorkerTasksFailed    *prometheus.CounterVec

	// Watcher 메트릭
	WatcherBlockHeight   *prometheus.GaugeVec
	WatcherCallbackCount *prometheus.GaugeVec
	WatcherLastTrigger   *prometheus.GaugeVec
}

// NewMetrics는 새로운 Metrics를 생성합니다.
func NewMetrics() *Metrics {
	return &Metrics{
		// HTTP 요청 메트릭
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "endpoint", "status_code"},
		),
		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint"},
		),
		HTTPRequestsInFlight: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "http_requests_in_flight",
				Help: "Number of HTTP requests currently being processed",
			},
			[]string{"method", "endpoint"},
		),

		// gRPC 요청 메트릭
		GRPCRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "grpc_requests_total",
				Help: "Total number of gRPC requests",
			},
			[]string{"service", "method", "status_code"},
		),
		GRPCRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "grpc_request_duration_seconds",
				Help:    "gRPC request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"service", "method"},
		),
		GRPCRequestsInFlight: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "grpc_requests_in_flight",
				Help: "Number of gRPC requests currently being processed",
			},
			[]string{"service", "method"},
		),

		// 데이터베이스 메트릭
		DatabaseConnectionsActive: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "database_connections_active",
				Help: "Number of active database connections",
			},
			[]string{"database"},
		),
		DatabaseConnectionsIdle: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "database_connections_idle",
				Help: "Number of idle database connections",
			},
			[]string{"database"},
		),
		DatabaseQueriesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "database_queries_total",
				Help: "Total number of database queries",
			},
			[]string{"database", "operation", "status"},
		),
		DatabaseQueryDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "database_query_duration_seconds",
				Help:    "Database query duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"database", "operation"},
		),

		// 큐 시스템 메트릭
		QueueTasksTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_tasks_total",
				Help: "Total number of queue tasks",
			},
			[]string{"queue", "task_type"},
		),
		QueueTasksInProgress: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "queue_tasks_in_progress",
				Help: "Number of queue tasks currently being processed",
			},
			[]string{"queue", "task_type"},
		),
		QueueTasksCompleted: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_tasks_completed_total",
				Help: "Total number of completed queue tasks",
			},
			[]string{"queue", "task_type"},
		),
		QueueTasksFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "queue_tasks_failed_total",
				Help: "Total number of failed queue tasks",
			},
			[]string{"queue", "task_type"},
		),

		// 블록체인 메트릭
		BlockchainTransactionsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "blockchain_transactions_total",
				Help: "Total number of blockchain transactions",
			},
			[]string{"network", "transaction_type", "status"},
		),
		BlockchainTransactionDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "blockchain_transaction_duration_seconds",
				Help:    "Blockchain transaction duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"network", "transaction_type"},
		),
		BlockchainBlocksProcessed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "blockchain_blocks_processed_total",
				Help: "Total number of processed blockchain blocks",
			},
			[]string{"network"},
		),
		BlockchainBlockProcessingTime: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "blockchain_block_processing_time_seconds",
				Help:    "Blockchain block processing time in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"network"},
		),

		// KMS 메트릭
		KMSRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "kms_requests_total",
				Help: "Total number of KMS requests",
			},
			[]string{"kms_type", "operation", "status"},
		),
		KMSRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "kms_request_duration_seconds",
				Help:    "KMS request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"kms_type", "operation"},
		),
		KMSRequestsFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "kms_requests_failed_total",
				Help: "Total number of failed KMS requests",
			},
			[]string{"kms_type", "operation"},
		),

		// CodeVASP 메트릭
		CodeVASPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "codevasp_requests_total",
				Help: "Total number of CodeVASP requests",
			},
			[]string{"endpoint", "status"},
		),
		CodeVASPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "codevasp_request_duration_seconds",
				Help:    "CodeVASP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"endpoint"},
		),
		CodeVASPRequestsFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "codevasp_requests_failed_total",
				Help: "Total number of failed CodeVASP requests",
			},
			[]string{"endpoint"},
		),

		// 시스템 메트릭
		SystemMemoryUsage: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "system_memory_usage_bytes",
				Help: "System memory usage in bytes",
			},
			[]string{"type"},
		),
		SystemCPUUsage: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "system_cpu_usage_percent",
				Help: "System CPU usage percentage",
			},
			[]string{"cpu"},
		),
		SystemGoroutines: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "system_goroutines",
				Help: "Number of goroutines",
			},
			[]string{},
		),
		SystemGCPauseDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "system_gc_pause_duration_seconds",
				Help:    "GC pause duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{},
		),

		// 워커 메트릭
		WorkerCount: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "worker_count",
				Help: "Number of active workers",
			},
			[]string{"worker_type"},
		),
		WorkerProcessingTime: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "worker_processing_time_seconds",
				Help:    "Worker task processing time in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"worker_type", "worker_id"},
		),
		WorkerTasksProcessed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "worker_tasks_processed_total",
				Help: "Total number of tasks processed by workers",
			},
			[]string{"worker_type", "worker_id"},
		),
		WorkerTasksFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "worker_tasks_failed_total",
				Help: "Total number of failed tasks by workers",
			},
			[]string{"worker_type", "worker_id"},
		),

		// Watcher 메트릭
		WatcherBlockHeight: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "watcher_block_height",
				Help: "Current block height being watched",
			},
			[]string{"chain"},
		),
		WatcherCallbackCount: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "watcher_callback_count",
				Help: "Number of callbacks registered for watcher",
			},
			[]string{"chain"},
		),
		WatcherLastTrigger: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "watcher_last_trigger_timestamp",
				Help: "Timestamp of last watcher trigger",
			},
			[]string{"chain"},
		),
	}
}

// RecordHTTPRequest는 HTTP 요청 메트릭을 기록합니다.
func (m *Metrics) RecordHTTPRequest(method, endpoint, statusCode string, duration time.Duration) {
	m.HTTPRequestsTotal.WithLabelValues(method, endpoint, statusCode).Inc()
	m.HTTPRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
}

// RecordHTTPRequestInFlight는 진행 중인 HTTP 요청 메트릭을 기록합니다.
func (m *Metrics) RecordHTTPRequestInFlight(method, endpoint string, delta float64) {
	m.HTTPRequestsInFlight.WithLabelValues(method, endpoint).Add(delta)
}

// RecordGRPCRequest는 gRPC 요청 메트릭을 기록합니다.
func (m *Metrics) RecordGRPCRequest(service, method, statusCode string, duration time.Duration) {
	m.GRPCRequestsTotal.WithLabelValues(service, method, statusCode).Inc()
	m.GRPCRequestDuration.WithLabelValues(service, method).Observe(duration.Seconds())
}

// RecordGRPCRequestInFlight는 진행 중인 gRPC 요청 메트릭을 기록합니다.
func (m *Metrics) RecordGRPCRequestInFlight(service, method string, delta float64) {
	m.GRPCRequestsInFlight.WithLabelValues(service, method).Add(delta)
}

// RecordDatabaseConnection은 데이터베이스 연결 메트릭을 기록합니다.
func (m *Metrics) RecordDatabaseConnection(database string, active, idle int) {
	m.DatabaseConnectionsActive.WithLabelValues(database).Set(float64(active))
	m.DatabaseConnectionsIdle.WithLabelValues(database).Set(float64(idle))
}

// RecordWorkerMetrics는 워커 메트릭을 기록합니다.
func (m *Metrics) RecordWorkerMetrics(workerType string, workerID string, processingTime time.Duration, success bool) {
	m.WorkerProcessingTime.WithLabelValues(workerType, workerID).Observe(processingTime.Seconds())

	if success {
		m.WorkerTasksProcessed.WithLabelValues(workerType, workerID).Inc()
	} else {
		m.WorkerTasksFailed.WithLabelValues(workerType, workerID).Inc()
	}
}

// SetWorkerCount는 활성 워커 수를 설정합니다.
func (m *Metrics) SetWorkerCount(workerType string, count int) {
	m.WorkerCount.WithLabelValues(workerType).Set(float64(count))
}

// RecordWatcherMetrics는 Watcher 메트릭을 기록합니다.
func (m *Metrics) RecordWatcherMetrics(chain string, blockHeight int64, callbackCount int) {
	m.WatcherBlockHeight.WithLabelValues(chain).Set(float64(blockHeight))
	m.WatcherCallbackCount.WithLabelValues(chain).Set(float64(callbackCount))
	m.WatcherLastTrigger.WithLabelValues(chain).SetToCurrentTime()
}

// RecordDatabaseQuery는 데이터베이스 쿼리 메트릭을 기록합니다.
func (m *Metrics) RecordDatabaseQuery(database, operation, status string, duration time.Duration) {
	m.DatabaseQueriesTotal.WithLabelValues(database, operation, status).Inc()
	m.DatabaseQueryDuration.WithLabelValues(database, operation).Observe(duration.Seconds())
}

// RecordQueueTask는 큐 작업 메트릭을 기록합니다.
func (m *Metrics) RecordQueueTask(queue, taskType string) {
	m.QueueTasksTotal.WithLabelValues(queue, taskType).Inc()
}

// RecordQueueTaskInProgress는 진행 중인 큐 작업 메트릭을 기록합니다.
func (m *Metrics) RecordQueueTaskInProgress(queue, taskType string, delta float64) {
	m.QueueTasksInProgress.WithLabelValues(queue, taskType).Add(delta)
}

// RecordQueueTaskCompleted는 완료된 큐 작업 메트릭을 기록합니다.
func (m *Metrics) RecordQueueTaskCompleted(queue, taskType string) {
	m.QueueTasksCompleted.WithLabelValues(queue, taskType).Inc()
}

// RecordQueueTaskFailed는 실패한 큐 작업 메트릭을 기록합니다.
func (m *Metrics) RecordQueueTaskFailed(queue, taskType string) {
	m.QueueTasksFailed.WithLabelValues(queue, taskType).Inc()
}

// RecordBlockchainTransaction은 블록체인 트랜잭션 메트릭을 기록합니다.
func (m *Metrics) RecordBlockchainTransaction(network, transactionType, status string, duration time.Duration) {
	m.BlockchainTransactionsTotal.WithLabelValues(network, transactionType, status).Inc()
	m.BlockchainTransactionDuration.WithLabelValues(network, transactionType).Observe(duration.Seconds())
}

// RecordBlockchainBlock은 블록체인 블록 메트릭을 기록합니다.
func (m *Metrics) RecordBlockchainBlock(network string, processingTime time.Duration) {
	m.BlockchainBlocksProcessed.WithLabelValues(network).Inc()
	m.BlockchainBlockProcessingTime.WithLabelValues(network).Observe(processingTime.Seconds())
}

// RecordKMSRequest는 KMS 요청 메트릭을 기록합니다.
func (m *Metrics) RecordKMSRequest(kmsType, operation, status string, duration time.Duration) {
	m.KMSRequestsTotal.WithLabelValues(kmsType, operation, status).Inc()
	m.KMSRequestDuration.WithLabelValues(kmsType, operation).Observe(duration.Seconds())
	if status == "failed" {
		m.KMSRequestsFailed.WithLabelValues(kmsType, operation).Inc()
	}
}

// RecordCodeVASPRequest는 CodeVASP 요청 메트릭을 기록합니다.
func (m *Metrics) RecordCodeVASPRequest(endpoint, status string, duration time.Duration) {
	m.CodeVASPRequestsTotal.WithLabelValues(endpoint, status).Inc()
	m.CodeVASPRequestDuration.WithLabelValues(endpoint).Observe(duration.Seconds())
	if status == "failed" {
		m.CodeVASPRequestsFailed.WithLabelValues(endpoint).Inc()
	}
}

// RecordSystemMemory는 시스템 메모리 메트릭을 기록합니다.
func (m *Metrics) RecordSystemMemory(memoryType string, usageBytes uint64) {
	m.SystemMemoryUsage.WithLabelValues(memoryType).Set(float64(usageBytes))
}

// RecordSystemCPU는 시스템 CPU 메트릭을 기록합니다.
func (m *Metrics) RecordSystemCPU(cpu string, usagePercent float64) {
	m.SystemCPUUsage.WithLabelValues(cpu).Set(usagePercent)
}

// RecordSystemGoroutines는 고루틴 메트릭을 기록합니다.
func (m *Metrics) RecordSystemGoroutines(count int) {
	m.SystemGoroutines.WithLabelValues().Set(float64(count))
}

// RecordSystemGCPause는 GC 일시정지 메트릭을 기록합니다.
func (m *Metrics) RecordSystemGCPause(duration time.Duration) {
	m.SystemGCPauseDuration.WithLabelValues().Observe(duration.Seconds())
}
