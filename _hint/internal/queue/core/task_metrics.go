package core

import (
	"fmt"
	"sync"
	"time"
)

// TaskProcessingMetrics holds comprehensive metrics for task processing
type TaskProcessingMetrics struct {
	mu sync.RWMutex

	// Processing duration metrics
	ProcessingDurations  map[string]*DurationMetrics        // by network
	StateTransitionTimes map[string]*StateTransitionMetrics // by network

	// Queue depth metrics
	QueueDepths map[TaskState]*QueueDepthMetrics

	// Error rate metrics
	ErrorRates map[string]*ErrorRateMetrics // by network and error category

	// Throughput metrics
	ThroughputMetrics map[string]*ThroughputMetrics // by network

	// Worker metrics
	WorkerMetrics map[int]*WorkerMetrics // by worker ID

	// Global counters
	TotalTasksProcessed int64
	TotalTasksSucceeded int64
	TotalTasksFailed    int64
	TotalRetries        int64

	// Timestamps
	StartTime   time.Time
	LastUpdated time.Time
}

// DurationMetrics tracks processing duration statistics
type DurationMetrics struct {
	Count       int64
	TotalTime   time.Duration
	MinTime     time.Duration
	MaxTime     time.Duration
	AverageTime time.Duration

	// Percentiles (approximated using histogram)
	P50 time.Duration
	P95 time.Duration
	P99 time.Duration

	// Recent samples for percentile calculation
	RecentSamples []time.Duration
	SampleIndex   int
}

// StateTransitionMetrics tracks time spent in each state
type StateTransitionMetrics struct {
	TransitionCounts    map[string]int64               // from_state->to_state
	TransitionTimes     map[string]*DurationMetrics    // from_state->to_state
	StateResidenceTimes map[TaskState]*DurationMetrics // time spent in each state
}

// QueueDepthMetrics tracks queue depth over time
type QueueDepthMetrics struct {
	CurrentDepth int
	MaxDepth     int
	MinDepth     int
	AverageDepth float64
	Samples      []QueueDepthSample
	SampleIndex  int
}

// QueueDepthSample represents a queue depth measurement at a point in time
type QueueDepthSample struct {
	Depth     int
	Timestamp time.Time
}

// ErrorRateMetrics tracks error rates by category
type ErrorRateMetrics struct {
	Network       string
	ErrorCategory string
	TotalErrors   int64
	TotalAttempts int64
	ErrorRate     float64
	RecentErrors  []ErrorSample
	SampleIndex   int
}

// ErrorSample represents an error occurrence
type ErrorSample struct {
	Timestamp time.Time
	Category  string
	Message   string
}

// ThroughputMetrics tracks task processing throughput
type ThroughputMetrics struct {
	Network           string
	TasksPerSecond    float64
	TasksPerMinute    float64
	TasksPerHour      float64
	PeakThroughput    float64
	ThroughputSamples []ThroughputSample
	SampleIndex       int
}

// ThroughputSample represents throughput at a point in time
type ThroughputSample struct {
	Timestamp      time.Time
	TasksProcessed int64
	Duration       time.Duration
}

// WorkerMetrics tracks individual worker performance
type WorkerMetrics struct {
	WorkerID       int
	TasksProcessed int64
	TasksSucceeded int64
	TasksFailed    int64
	AverageTime    time.Duration
	LastActivity   time.Time
	CurrentTask    string // current task UUID being processed
	IsActive       bool
}

// NewTaskProcessingMetrics creates a new metrics instance
func NewTaskProcessingMetrics() *TaskProcessingMetrics {
	return &TaskProcessingMetrics{
		ProcessingDurations:  make(map[string]*DurationMetrics),
		StateTransitionTimes: make(map[string]*StateTransitionMetrics),
		QueueDepths:          make(map[TaskState]*QueueDepthMetrics),
		ErrorRates:           make(map[string]*ErrorRateMetrics),
		ThroughputMetrics:    make(map[string]*ThroughputMetrics),
		WorkerMetrics:        make(map[int]*WorkerMetrics),
		StartTime:            time.Now(),
		LastUpdated:          time.Now(),
	}
}

// RecordTaskProcessed records a completed task processing
func (m *TaskProcessingMetrics) RecordTaskProcessed(network string, workerID int, duration time.Duration, success bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalTasksProcessed++
	if success {
		m.TotalTasksSucceeded++
	} else {
		m.TotalTasksFailed++
	}
	m.LastUpdated = time.Now()

	// Update processing duration metrics
	if _, exists := m.ProcessingDurations[network]; !exists {
		m.ProcessingDurations[network] = &DurationMetrics{
			MinTime:       duration,
			MaxTime:       duration,
			RecentSamples: make([]time.Duration, 1000), // Keep last 1000 samples
		}
	}
	m.updateDurationMetrics(m.ProcessingDurations[network], duration)

	// Update worker metrics
	if _, exists := m.WorkerMetrics[workerID]; !exists {
		m.WorkerMetrics[workerID] = &WorkerMetrics{
			WorkerID: workerID,
		}
	}
	worker := m.WorkerMetrics[workerID]
	worker.TasksProcessed++
	if success {
		worker.TasksSucceeded++
	} else {
		worker.TasksFailed++
	}
	worker.LastActivity = time.Now()
	worker.IsActive = false
	worker.CurrentTask = ""

	// Update average time for worker
	if worker.TasksProcessed > 0 {
		worker.AverageTime = time.Duration(
			(int64(worker.AverageTime)*worker.TasksProcessed + int64(duration)) / (worker.TasksProcessed + 1),
		)
	} else {
		worker.AverageTime = duration
	}

	// Update throughput metrics
	m.updateThroughputMetrics(network)
}

// RecordStateTransition records a state transition
func (m *TaskProcessingMetrics) RecordStateTransition(network string, fromState, toState TaskState, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.StateTransitionTimes[network]; !exists {
		m.StateTransitionTimes[network] = &StateTransitionMetrics{
			TransitionCounts:    make(map[string]int64),
			TransitionTimes:     make(map[string]*DurationMetrics),
			StateResidenceTimes: make(map[TaskState]*DurationMetrics),
		}
	}

	stm := m.StateTransitionTimes[network]
	transitionKey := fmt.Sprintf("%s->%s", fromState.String(), toState.String())

	// Update transition count
	stm.TransitionCounts[transitionKey]++

	// Update transition time
	if _, exists := stm.TransitionTimes[transitionKey]; !exists {
		stm.TransitionTimes[transitionKey] = &DurationMetrics{
			MinTime:       duration,
			MaxTime:       duration,
			RecentSamples: make([]time.Duration, 100),
		}
	}
	m.updateDurationMetrics(stm.TransitionTimes[transitionKey], duration)

	// Update state residence time (time spent in fromState)
	if _, exists := stm.StateResidenceTimes[fromState]; !exists {
		stm.StateResidenceTimes[fromState] = &DurationMetrics{
			MinTime:       duration,
			MaxTime:       duration,
			RecentSamples: make([]time.Duration, 100),
		}
	}
	m.updateDurationMetrics(stm.StateResidenceTimes[fromState], duration)

	m.LastUpdated = time.Now()
}

// RecordQueueDepth records current queue depth for a state
func (m *TaskProcessingMetrics) RecordQueueDepth(state TaskState, depth int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.QueueDepths[state]; !exists {
		m.QueueDepths[state] = &QueueDepthMetrics{
			CurrentDepth: depth,
			MaxDepth:     depth,
			MinDepth:     depth,
			Samples:      make([]QueueDepthSample, 1440), // 24 hours of minute samples
		}
	}

	qd := m.QueueDepths[state]
	qd.CurrentDepth = depth

	if depth > qd.MaxDepth {
		qd.MaxDepth = depth
	}
	if depth < qd.MinDepth {
		qd.MinDepth = depth
	}

	// Add sample
	sample := QueueDepthSample{
		Depth:     depth,
		Timestamp: time.Now(),
	}
	qd.Samples[qd.SampleIndex] = sample
	qd.SampleIndex = (qd.SampleIndex + 1) % len(qd.Samples)

	// Update average
	m.updateQueueDepthAverage(qd)
	m.LastUpdated = time.Now()
}

// RecordError records an error occurrence
func (m *TaskProcessingMetrics) RecordError(network, category, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := fmt.Sprintf("%s:%s", network, category)
	if _, exists := m.ErrorRates[key]; !exists {
		m.ErrorRates[key] = &ErrorRateMetrics{
			Network:       network,
			ErrorCategory: category,
			RecentErrors:  make([]ErrorSample, 1000),
		}
	}

	er := m.ErrorRates[key]
	er.TotalErrors++
	er.TotalAttempts++

	// Add error sample
	sample := ErrorSample{
		Timestamp: time.Now(),
		Category:  category,
		Message:   message,
	}
	er.RecentErrors[er.SampleIndex] = sample
	er.SampleIndex = (er.SampleIndex + 1) % len(er.RecentErrors)

	// Update error rate
	if er.TotalAttempts > 0 {
		er.ErrorRate = float64(er.TotalErrors) / float64(er.TotalAttempts)
	}

	m.LastUpdated = time.Now()
}

// RecordRetry records a retry attempt
func (m *TaskProcessingMetrics) RecordRetry(network string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TotalRetries++

	// Also record as an attempt for error rate calculation
	key := fmt.Sprintf("%s:retry", network)
	if _, exists := m.ErrorRates[key]; !exists {
		m.ErrorRates[key] = &ErrorRateMetrics{
			Network:       network,
			ErrorCategory: "retry",
			RecentErrors:  make([]ErrorSample, 1000),
		}
	}
	m.ErrorRates[key].TotalAttempts++

	m.LastUpdated = time.Now()
}

// SetWorkerActive marks a worker as active and processing a task
func (m *TaskProcessingMetrics) SetWorkerActive(workerID int, taskUUID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.WorkerMetrics[workerID]; !exists {
		m.WorkerMetrics[workerID] = &WorkerMetrics{
			WorkerID: workerID,
		}
	}

	worker := m.WorkerMetrics[workerID]
	worker.IsActive = true
	worker.CurrentTask = taskUUID
	worker.LastActivity = time.Now()
}

// updateDurationMetrics updates duration statistics
func (m *TaskProcessingMetrics) updateDurationMetrics(dm *DurationMetrics, duration time.Duration) {
	dm.Count++
	dm.TotalTime += duration

	if duration < dm.MinTime || dm.MinTime == 0 {
		dm.MinTime = duration
	}
	if duration > dm.MaxTime {
		dm.MaxTime = duration
	}

	// Update average
	if dm.Count > 0 {
		dm.AverageTime = dm.TotalTime / time.Duration(dm.Count)
	}

	// Add to recent samples for percentile calculation
	dm.RecentSamples[dm.SampleIndex] = duration
	dm.SampleIndex = (dm.SampleIndex + 1) % len(dm.RecentSamples)

	// Update percentiles (simplified approximation)
	m.updatePercentiles(dm)
}

// updatePercentiles calculates approximate percentiles from recent samples
func (m *TaskProcessingMetrics) updatePercentiles(dm *DurationMetrics) {
	// Simple approximation - in production, consider using a proper quantile estimator
	samples := make([]time.Duration, 0, len(dm.RecentSamples))
	for _, sample := range dm.RecentSamples {
		if sample > 0 {
			samples = append(samples, sample)
		}
	}

	if len(samples) == 0 {
		return
	}

	// Sort samples (simplified - in production use more efficient method)
	for i := 0; i < len(samples)-1; i++ {
		for j := i + 1; j < len(samples); j++ {
			if samples[i] > samples[j] {
				samples[i], samples[j] = samples[j], samples[i]
			}
		}
	}

	// Calculate percentiles
	if len(samples) > 0 {
		dm.P50 = samples[len(samples)*50/100]
		dm.P95 = samples[len(samples)*95/100]
		dm.P99 = samples[len(samples)*99/100]
	}
}

// updateQueueDepthAverage updates the average queue depth
func (m *TaskProcessingMetrics) updateQueueDepthAverage(qd *QueueDepthMetrics) {
	total := 0
	count := 0

	for _, sample := range qd.Samples {
		if !sample.Timestamp.IsZero() {
			total += sample.Depth
			count++
		}
	}

	if count > 0 {
		qd.AverageDepth = float64(total) / float64(count)
	}
}

// updateThroughputMetrics updates throughput calculations
func (m *TaskProcessingMetrics) updateThroughputMetrics(network string) {
	if _, exists := m.ThroughputMetrics[network]; !exists {
		m.ThroughputMetrics[network] = &ThroughputMetrics{
			Network:           network,
			ThroughputSamples: make([]ThroughputSample, 60), // 1 hour of minute samples
		}
	}

	tm := m.ThroughputMetrics[network]
	now := time.Now()

	// Calculate throughput over different time windows
	elapsed := now.Sub(m.StartTime)
	if elapsed > 0 {
		tm.TasksPerSecond = float64(m.TotalTasksProcessed) / elapsed.Seconds()
		tm.TasksPerMinute = tm.TasksPerSecond * 60
		tm.TasksPerHour = tm.TasksPerMinute * 60

		if tm.TasksPerSecond > tm.PeakThroughput {
			tm.PeakThroughput = tm.TasksPerSecond
		}
	}

	// Add throughput sample
	sample := ThroughputSample{
		Timestamp:      now,
		TasksProcessed: m.TotalTasksProcessed,
		Duration:       elapsed,
	}
	tm.ThroughputSamples[tm.SampleIndex] = sample
	tm.SampleIndex = (tm.SampleIndex + 1) % len(tm.ThroughputSamples)
}

// GetSnapshot returns a snapshot of current metrics
func (m *TaskProcessingMetrics) GetSnapshot() *TaskProcessingMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Create a deep copy of metrics for safe access
	snapshot := &TaskProcessingMetrics{
		ProcessingDurations:  make(map[string]*DurationMetrics),
		StateTransitionTimes: make(map[string]*StateTransitionMetrics),
		QueueDepths:          make(map[TaskState]*QueueDepthMetrics),
		ErrorRates:           make(map[string]*ErrorRateMetrics),
		ThroughputMetrics:    make(map[string]*ThroughputMetrics),
		WorkerMetrics:        make(map[int]*WorkerMetrics),
		TotalTasksProcessed:  m.TotalTasksProcessed,
		TotalTasksSucceeded:  m.TotalTasksSucceeded,
		TotalTasksFailed:     m.TotalTasksFailed,
		TotalRetries:         m.TotalRetries,
		StartTime:            m.StartTime,
		LastUpdated:          m.LastUpdated,
	}

	// Copy processing durations
	for k, v := range m.ProcessingDurations {
		snapshot.ProcessingDurations[k] = &DurationMetrics{
			Count:       v.Count,
			TotalTime:   v.TotalTime,
			MinTime:     v.MinTime,
			MaxTime:     v.MaxTime,
			AverageTime: v.AverageTime,
			P50:         v.P50,
			P95:         v.P95,
			P99:         v.P99,
		}
	}

	// Copy worker metrics
	for k, v := range m.WorkerMetrics {
		snapshot.WorkerMetrics[k] = &WorkerMetrics{
			WorkerID:       v.WorkerID,
			TasksProcessed: v.TasksProcessed,
			TasksSucceeded: v.TasksSucceeded,
			TasksFailed:    v.TasksFailed,
			AverageTime:    v.AverageTime,
			LastActivity:   v.LastActivity,
			CurrentTask:    v.CurrentTask,
			IsActive:       v.IsActive,
		}
	}

	// Copy other metrics (simplified for brevity)
	// In production, implement full deep copy for all nested structures

	return snapshot
}

// GetSummary returns a summary of key metrics
func (m *TaskProcessingMetrics) GetSummary() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	uptime := time.Since(m.StartTime)
	successRate := float64(0)
	if m.TotalTasksProcessed > 0 {
		successRate = float64(m.TotalTasksSucceeded) / float64(m.TotalTasksProcessed) * 100
	}

	return map[string]interface{}{
		"uptime":                uptime.String(),
		"total_tasks_processed": m.TotalTasksProcessed,
		"total_tasks_succeeded": m.TotalTasksSucceeded,
		"total_tasks_failed":    m.TotalTasksFailed,
		"total_retries":         m.TotalRetries,
		"success_rate_percent":  successRate,
		"active_workers":        m.getActiveWorkerCount(),
		"last_updated":          m.LastUpdated,
	}
}

// getActiveWorkerCount returns the number of currently active workers
func (m *TaskProcessingMetrics) getActiveWorkerCount() int {
	count := 0
	for _, worker := range m.WorkerMetrics {
		if worker.IsActive {
			count++
		}
	}
	return count
}
