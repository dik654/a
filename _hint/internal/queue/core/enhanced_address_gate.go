package core

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrQueueFull     = errors.New("address queue full")
	ErrLockTimeout   = errors.New("lock acquisition timeout")
	ErrGateShutdown  = errors.New("address gate is shutting down")
	ErrInvalidConfig = errors.New("invalid address gate configuration")
)

// AddressGateConfig holds configuration for the enhanced address gate
type AddressGateConfig struct {
	MaxPerAddr      int           // Maximum waiters per address
	GlobalCap       int           // Global maximum waiters
	LockTimeout     time.Duration // Timeout for lock acquisition
	CleanupInterval time.Duration // Interval for cleaning up unused semaphores
	MetricsEnabled  bool          // Enable metrics collection
}

// DefaultAddressGateConfig returns a default configuration
func DefaultAddressGateConfig() *AddressGateConfig {
	return &AddressGateConfig{
		MaxPerAddr:      10,
		GlobalCap:       1000,
		LockTimeout:     30 * time.Second,
		CleanupInterval: 5 * time.Minute,
		MetricsEnabled:  true,
	}
}

// Validate checks if the configuration is valid
func (c *AddressGateConfig) Validate() error {
	if c.MaxPerAddr <= 0 {
		return fmt.Errorf("%w: MaxPerAddr must be positive", ErrInvalidConfig)
	}
	if c.GlobalCap <= 0 {
		return fmt.Errorf("%w: GlobalCap must be positive", ErrInvalidConfig)
	}
	if c.LockTimeout <= 0 {
		return fmt.Errorf("%w: LockTimeout must be positive", ErrLockTimeout)
	}
	if c.CleanupInterval <= 0 {
		return fmt.Errorf("%w: CleanupInterval must be positive", ErrInvalidConfig)
	}
	return nil
}

// AddressGateMetrics holds metrics for monitoring
type AddressGateMetrics struct {
	TotalAcquisitions int64         // Total lock acquisitions
	TotalReleases     int64         // Total lock releases
	TotalTimeouts     int64         // Total timeout occurrences
	TotalQueueFull    int64         // Total queue full rejections
	CurrentWaiters    int           // Current number of waiters
	CurrentHolders    int           // Current number of lock holders
	AverageWaitTime   time.Duration // Average wait time for lock acquisition
	MaxWaitTime       time.Duration // Maximum wait time observed
	ActiveAddresses   int           // Number of addresses with active locks/waiters

	// Per-address metrics
	AddressMetrics map[string]*AddressMetric
	mu             sync.RWMutex
}

// AddressMetric holds metrics for a specific address
type AddressMetric struct {
	Address         string
	CurrentWaiters  int
	CurrentHolders  int
	TotalAcquired   int64
	TotalReleased   int64
	AverageWaitTime time.Duration
	LastActivity    time.Time
}

// NewAddressGateMetrics creates new metrics instance
func NewAddressGateMetrics() *AddressGateMetrics {
	return &AddressGateMetrics{
		AddressMetrics: make(map[string]*AddressMetric),
	}
}

// GetSnapshot returns a snapshot of current metrics
func (m *AddressGateMetrics) GetSnapshot() *AddressGateMetrics {
	m.mu.RLock()
	defer m.mu.RUnlock()

	snapshot := &AddressGateMetrics{
		TotalAcquisitions: m.TotalAcquisitions,
		TotalReleases:     m.TotalReleases,
		TotalTimeouts:     m.TotalTimeouts,
		TotalQueueFull:    m.TotalQueueFull,
		CurrentWaiters:    m.CurrentWaiters,
		CurrentHolders:    m.CurrentHolders,
		AverageWaitTime:   m.AverageWaitTime,
		MaxWaitTime:       m.MaxWaitTime,
		ActiveAddresses:   m.ActiveAddresses,
		AddressMetrics:    make(map[string]*AddressMetric),
	}

	for k, v := range m.AddressMetrics {
		snapshot.AddressMetrics[k] = &AddressMetric{
			Address:         v.Address,
			CurrentWaiters:  v.CurrentWaiters,
			CurrentHolders:  v.CurrentHolders,
			TotalAcquired:   v.TotalAcquired,
			TotalReleased:   v.TotalReleased,
			AverageWaitTime: v.AverageWaitTime,
			LastActivity:    v.LastActivity,
		}
	}

	return snapshot
}

// EnhancedAddressGate provides improved address-based locking with deadlock prevention and monitoring
type EnhancedAddressGate struct {
	config  *AddressGateConfig
	metrics *AddressGateMetrics

	mu           sync.RWMutex
	sem          map[string]chan struct{} // Per-address semaphores
	waiters      map[string]int           // Per-address waiter count
	holders      map[string]int           // Per-address holder count
	globalQueued int                      // Total waiters across all addresses

	// Cleanup and shutdown
	cleanupTicker *time.Ticker
	shutdownCh    chan struct{}
	shutdownOnce  sync.Once
	wg            sync.WaitGroup
}

// NewEnhancedAddressGate creates a new enhanced address gate
func NewEnhancedAddressGate(config *AddressGateConfig) (*EnhancedAddressGate, error) {
	if config == nil {
		config = DefaultAddressGateConfig()
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	gate := &EnhancedAddressGate{
		config:        config,
		metrics:       NewAddressGateMetrics(),
		sem:           make(map[string]chan struct{}),
		waiters:       make(map[string]int),
		holders:       make(map[string]int),
		shutdownCh:    make(chan struct{}),
		cleanupTicker: time.NewTicker(config.CleanupInterval),
	}

	// Start cleanup goroutine
	gate.wg.Add(1)
	go gate.cleanupRoutine()

	return gate, nil
}

// keyOf creates a unique key for network and address combination
func keyOf(network, from string) string {
	return fmt.Sprintf("%s|%s", network, from)
}

// Acquire attempts to acquire a lock for the given network and address
func (g *EnhancedAddressGate) Acquire(ctx context.Context, network, from string) (func(), error) {
	if from == "" {
		// No address means no serialization needed
		return func() {}, nil
	}

	select {
	case <-g.shutdownCh:
		return nil, ErrGateShutdown
	default:
	}

	key := keyOf(network, from)
	startTime := time.Now()

	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, g.config.LockTimeout)
	defer cancel()

	// Prepare semaphore and check queue limits
	ch, err := g.prepareSemaphore(key)
	if err != nil {
		g.recordMetric("queue_full", key, startTime)
		return nil, err
	}

	// Register as waiter
	g.registerWaiter(key)

	// Attempt to acquire lock with timeout
	select {
	case <-timeoutCtx.Done():
		g.unregisterWaiter(key)
		g.recordMetric("timeout", key, startTime)
		if errors.Is(timeoutCtx.Err(), context.DeadlineExceeded) {
			return nil, ErrLockTimeout
		}
		return nil, timeoutCtx.Err()

	case <-g.shutdownCh:
		g.unregisterWaiter(key)
		return nil, ErrGateShutdown

	case <-ch:
		// Successfully acquired lock
		g.promoteWaiterToHolder(key)
		g.recordMetric("acquired", key, startTime)

		released := false
		release := func() {
			if released {
				return
			}
			released = true
			g.releaseLock(key, ch)
		}

		return release, nil
	}
}

// prepareSemaphore ensures semaphore exists and checks queue limits
func (g *EnhancedAddressGate) prepareSemaphore(key string) (chan struct{}, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Check queue limits before proceeding
	if g.waiters[key] >= g.config.MaxPerAddr || g.globalQueued >= g.config.GlobalCap {
		return nil, ErrQueueFull
	}

	// Get or create semaphore
	ch, exists := g.sem[key]
	if !exists {
		ch = make(chan struct{}, 1)
		// Initialize with one token (allows one concurrent holder)
		ch <- struct{}{}
		g.sem[key] = ch
	}

	return ch, nil
}

// registerWaiter increments waiter counts
func (g *EnhancedAddressGate) registerWaiter(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.waiters[key]++
	g.globalQueued++

	if g.config.MetricsEnabled {
		g.metrics.mu.Lock()
		g.metrics.CurrentWaiters++
		if _, exists := g.metrics.AddressMetrics[key]; !exists {
			g.metrics.AddressMetrics[key] = &AddressMetric{
				Address: key,
			}
		}
		g.metrics.AddressMetrics[key].CurrentWaiters++
		g.metrics.AddressMetrics[key].LastActivity = time.Now()
		g.metrics.mu.Unlock()
	}
}

// unregisterWaiter decrements waiter counts
func (g *EnhancedAddressGate) unregisterWaiter(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.waiters[key] > 0 {
		g.waiters[key]--
		g.globalQueued--
	}

	if g.config.MetricsEnabled {
		g.metrics.mu.Lock()
		if g.metrics.CurrentWaiters > 0 {
			g.metrics.CurrentWaiters--
		}
		if metric, exists := g.metrics.AddressMetrics[key]; exists && metric.CurrentWaiters > 0 {
			metric.CurrentWaiters--
			metric.LastActivity = time.Now()
		}
		g.metrics.mu.Unlock()
	}
}

// promoteWaiterToHolder moves a waiter to holder status
func (g *EnhancedAddressGate) promoteWaiterToHolder(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.waiters[key] > 0 {
		g.waiters[key]--
		g.globalQueued--
	}
	g.holders[key]++

	if g.config.MetricsEnabled {
		g.metrics.mu.Lock()
		if g.metrics.CurrentWaiters > 0 {
			g.metrics.CurrentWaiters--
		}
		g.metrics.CurrentHolders++
		g.metrics.TotalAcquisitions++

		if metric, exists := g.metrics.AddressMetrics[key]; exists {
			if metric.CurrentWaiters > 0 {
				metric.CurrentWaiters--
			}
			metric.CurrentHolders++
			metric.TotalAcquired++
			metric.LastActivity = time.Now()
		}
		g.metrics.mu.Unlock()
	}
}

// releaseLock releases the lock and returns token to semaphore
func (g *EnhancedAddressGate) releaseLock(key string, ch chan struct{}) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.holders[key] > 0 {
		g.holders[key]--
	}

	// Return token to semaphore
	select {
	case ch <- struct{}{}:
	default:
		// Should not happen in normal operation
	}

	if g.config.MetricsEnabled {
		g.metrics.mu.Lock()
		if g.metrics.CurrentHolders > 0 {
			g.metrics.CurrentHolders--
		}
		g.metrics.TotalReleases++

		if metric, exists := g.metrics.AddressMetrics[key]; exists {
			if metric.CurrentHolders > 0 {
				metric.CurrentHolders--
			}
			metric.TotalReleased++
			metric.LastActivity = time.Now()
		}
		g.metrics.mu.Unlock()
	}
}

// recordMetric records various metrics
func (g *EnhancedAddressGate) recordMetric(eventType, key string, startTime time.Time) {
	if !g.config.MetricsEnabled {
		return
	}

	waitTime := time.Since(startTime)

	g.metrics.mu.Lock()
	defer g.metrics.mu.Unlock()

	switch eventType {
	case "timeout":
		g.metrics.TotalTimeouts++
	case "queue_full":
		g.metrics.TotalQueueFull++
	case "acquired":
		// Update wait time statistics
		if waitTime > g.metrics.MaxWaitTime {
			g.metrics.MaxWaitTime = waitTime
		}

		// Simple moving average for wait time
		if g.metrics.TotalAcquisitions > 0 {
			g.metrics.AverageWaitTime = time.Duration(
				(int64(g.metrics.AverageWaitTime)*g.metrics.TotalAcquisitions + int64(waitTime)) /
					(g.metrics.TotalAcquisitions + 1),
			)
		} else {
			g.metrics.AverageWaitTime = waitTime
		}

		// Update per-address metrics
		if metric, exists := g.metrics.AddressMetrics[key]; exists {
			if metric.TotalAcquired > 0 {
				metric.AverageWaitTime = time.Duration(
					(int64(metric.AverageWaitTime)*metric.TotalAcquired + int64(waitTime)) /
						(metric.TotalAcquired + 1),
				)
			} else {
				metric.AverageWaitTime = waitTime
			}
		}
	}
}

// GetMetrics returns current metrics snapshot
func (g *EnhancedAddressGate) GetMetrics() *AddressGateMetrics {
	return g.metrics.GetSnapshot()
}

// GetQueueDepth returns current queue depth information
func (g *EnhancedAddressGate) GetQueueDepth() (globalWaiters int, perAddressWaiters map[string]int) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	perAddr := make(map[string]int, len(g.waiters))
	for k, v := range g.waiters {
		if v > 0 {
			perAddr[k] = v
		}
	}

	return g.globalQueued, perAddr
}

// GetActiveAddresses returns addresses with active locks or waiters
func (g *EnhancedAddressGate) GetActiveAddresses() []string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var active []string
	for key := range g.sem {
		if g.waiters[key] > 0 || g.holders[key] > 0 {
			active = append(active, key)
		}
	}

	return active
}

// cleanupRoutine periodically cleans up unused semaphores
func (g *EnhancedAddressGate) cleanupRoutine() {
	defer g.wg.Done()

	for {
		select {
		case <-g.cleanupTicker.C:
			g.cleanup()
		case <-g.shutdownCh:
			return
		}
	}
}

// cleanup removes unused semaphores to prevent memory leaks
func (g *EnhancedAddressGate) cleanup() {
	g.mu.Lock()
	defer g.mu.Unlock()

	for key := range g.sem {
		// Remove semaphores with no waiters or holders
		if g.waiters[key] == 0 && g.holders[key] == 0 {
			// Check if semaphore has a token (meaning no one is using it)
			select {
			case <-g.sem[key]:
				// Token was available, safe to delete
				close(g.sem[key])
				delete(g.sem, key)
				delete(g.waiters, key)
				delete(g.holders, key)
			default:
				// Token not available, someone might be using it
			}
		}
	}

	// Clean up old metrics
	if g.config.MetricsEnabled {
		g.metrics.mu.Lock()
		cutoff := time.Now().Add(-24 * time.Hour) // Keep metrics for 24 hours
		for key, metric := range g.metrics.AddressMetrics {
			if metric.CurrentWaiters == 0 && metric.CurrentHolders == 0 && metric.LastActivity.Before(cutoff) {
				delete(g.metrics.AddressMetrics, key)
			}
		}
		g.metrics.ActiveAddresses = len(g.metrics.AddressMetrics)
		g.metrics.mu.Unlock()
	}
}

// Shutdown gracefully shuts down the address gate
func (g *EnhancedAddressGate) Shutdown(ctx context.Context) error {
	g.shutdownOnce.Do(func() {
		close(g.shutdownCh)
		g.cleanupTicker.Stop()
	})

	// Wait for cleanup routine to finish
	done := make(chan struct{})
	go func() {
		g.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// HealthCheck returns the health status of the address gate
func (g *EnhancedAddressGate) HealthCheck() error {
	select {
	case <-g.shutdownCh:
		return ErrGateShutdown
	default:
	}

	// Check if queue is near capacity
	g.mu.RLock()
	queueUtilization := float64(g.globalQueued) / float64(g.config.GlobalCap)
	g.mu.RUnlock()

	if queueUtilization > 0.9 {
		return fmt.Errorf("address gate queue utilization high: %.2f%%", queueUtilization*100)
	}

	return nil
}
