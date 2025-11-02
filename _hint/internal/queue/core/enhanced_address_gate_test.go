package core

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestEnhancedAddressGateBasicAcquisition(t *testing.T) {
	config := DefaultAddressGateConfig()
	config.LockTimeout = 1 * time.Second

	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}
	defer gate.Shutdown(context.Background())

	ctx := context.Background()
	network := "ethereum"
	address := "0x123"

	// Test basic acquisition and release
	release, err := gate.Acquire(ctx, network, address)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	if release == nil {
		t.Fatal("Acquire() returned nil release function")
	}

	// Release the lock
	release()

	// Should be able to acquire again
	release2, err := gate.Acquire(ctx, network, address)
	if err != nil {
		t.Fatalf("Second Acquire() error = %v", err)
	}
	release2()
}

func TestEnhancedAddressGateEmptyAddress(t *testing.T) {
	config := DefaultAddressGateConfig()
	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}
	defer gate.Shutdown(context.Background())

	ctx := context.Background()
	network := "ethereum"

	// Empty address should return immediately without locking
	release, err := gate.Acquire(ctx, network, "")
	if err != nil {
		t.Fatalf("Acquire() with empty address error = %v", err)
	}

	if release == nil {
		t.Fatal("Acquire() returned nil release function")
	}

	// Should be safe to call multiple times
	release()
	release()
}

func TestEnhancedAddressGateConcurrentAccess(t *testing.T) {
	config := DefaultAddressGateConfig()
	config.LockTimeout = 2 * time.Second

	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}
	defer gate.Shutdown(context.Background())

	ctx := context.Background()
	network := "ethereum"
	address := "0x123"

	var wg sync.WaitGroup
	results := make(chan error, 2)

	// First goroutine acquires lock and holds it
	wg.Add(1)
	go func() {
		defer wg.Done()
		release, err := gate.Acquire(ctx, network, address)
		if err != nil {
			results <- err
			return
		}

		// Hold lock for a short time
		time.Sleep(500 * time.Millisecond)
		release()
		results <- nil
	}()

	// Second goroutine tries to acquire same lock
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Wait a bit to ensure first goroutine gets lock first
		time.Sleep(100 * time.Millisecond)

		start := time.Now()
		release, err := gate.Acquire(ctx, network, address)
		duration := time.Since(start)

		if err != nil {
			results <- err
			return
		}

		// Should have waited for first goroutine to release
		if duration < 400*time.Millisecond {
			results <- err
			return
		}

		release()
		results <- nil
	}()

	wg.Wait()
	close(results)

	// Check both goroutines succeeded
	errorCount := 0
	for err := range results {
		if err != nil {
			t.Errorf("Concurrent access error: %v", err)
			errorCount++
		}
	}

	if errorCount > 0 {
		t.Fatalf("Expected 0 errors, got %d", errorCount)
	}
}

func TestEnhancedAddressGateTimeout(t *testing.T) {
	config := DefaultAddressGateConfig()
	config.LockTimeout = 100 * time.Millisecond

	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}
	defer gate.Shutdown(context.Background())

	ctx := context.Background()
	network := "ethereum"
	address := "0x123"

	// First goroutine acquires and holds lock
	release1, err := gate.Acquire(ctx, network, address)
	if err != nil {
		t.Fatalf("First Acquire() error = %v", err)
	}

	// Second goroutine should timeout
	start := time.Now()
	_, err = gate.Acquire(ctx, network, address)
	duration := time.Since(start)

	if err != ErrLockTimeout {
		t.Errorf("Expected ErrLockTimeout, got %v", err)
	}

	// Should have timed out around the configured timeout
	if duration < 90*time.Millisecond || duration > 200*time.Millisecond {
		t.Errorf("Timeout duration = %v, expected around 100ms", duration)
	}

	release1()
}

func TestEnhancedAddressGateQueueFull(t *testing.T) {
	config := DefaultAddressGateConfig()
	config.MaxPerAddr = 1
	config.GlobalCap = 2

	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}
	defer gate.Shutdown(context.Background())

	ctx := context.Background()
	network := "ethereum"
	address := "0x123"

	// First acquisition should succeed (holder)
	release1, err := gate.Acquire(ctx, network, address)
	if err != nil {
		t.Fatalf("First Acquire() error = %v", err)
	}

	// Second acquisition should wait (waiter)
	go func() {
		time.Sleep(100 * time.Millisecond)
		_, err := gate.Acquire(ctx, network, address)
		if err != nil {
			t.Logf("Second acquire error (expected): %v", err)
		}
	}()

	// Wait for second goroutine to register as waiter
	time.Sleep(50 * time.Millisecond)

	// Third acquisition should fail with queue full
	_, err = gate.Acquire(ctx, network, address)
	if err != ErrQueueFull {
		t.Errorf("Expected ErrQueueFull, got %v", err)
	}

	release1()
}

func TestEnhancedAddressGateMetrics(t *testing.T) {
	config := DefaultAddressGateConfig()
	config.MetricsEnabled = true

	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}
	defer gate.Shutdown(context.Background())

	ctx := context.Background()
	network := "ethereum"
	address := "0x123"

	// Perform some operations
	release, err := gate.Acquire(ctx, network, address)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	metrics := gate.GetMetrics()
	if metrics.TotalAcquisitions != 1 {
		t.Errorf("Expected 1 acquisition, got %d", metrics.TotalAcquisitions)
	}

	if metrics.CurrentHolders != 1 {
		t.Errorf("Expected 1 holder, got %d", metrics.CurrentHolders)
	}

	release()

	metrics = gate.GetMetrics()
	if metrics.TotalReleases != 1 {
		t.Errorf("Expected 1 release, got %d", metrics.TotalReleases)
	}

	if metrics.CurrentHolders != 0 {
		t.Errorf("Expected 0 holders after release, got %d", metrics.CurrentHolders)
	}
}

func TestEnhancedAddressGateQueueDepth(t *testing.T) {
	config := DefaultAddressGateConfig()
	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}
	defer gate.Shutdown(context.Background())

	ctx := context.Background()
	network := "ethereum"
	address := "0x123"

	// Initially no waiters
	globalWaiters, perAddr := gate.GetQueueDepth()
	if globalWaiters != 0 {
		t.Errorf("Expected 0 global waiters, got %d", globalWaiters)
	}

	// Acquire lock (becomes holder, not waiter)
	release, err := gate.Acquire(ctx, network, address)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	// Start a waiter in background
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		gate.Acquire(ctx, network, address) // Will timeout
	}()

	// Wait for waiter to register
	time.Sleep(50 * time.Millisecond)

	globalWaiters, perAddr = gate.GetQueueDepth()
	if globalWaiters != 1 {
		t.Errorf("Expected 1 global waiter, got %d", globalWaiters)
	}

	if perAddr[keyOf(network, address)] != 1 {
		t.Errorf("Expected 1 waiter for address, got %d", perAddr[keyOf(network, address)])
	}

	release()
	wg.Wait()

	// After release and timeout, should be back to 0
	time.Sleep(10 * time.Millisecond)
	globalWaiters, _ = gate.GetQueueDepth()
	if globalWaiters != 0 {
		t.Errorf("Expected 0 global waiters after release, got %d", globalWaiters)
	}
}

func TestEnhancedAddressGateHealthCheck(t *testing.T) {
	config := DefaultAddressGateConfig()
	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}

	// Should be healthy initially
	if err := gate.HealthCheck(); err != nil {
		t.Errorf("HealthCheck() error = %v, want nil", err)
	}

	// Shutdown and check health
	gate.Shutdown(context.Background())

	if err := gate.HealthCheck(); err != ErrGateShutdown {
		t.Errorf("HealthCheck() after shutdown = %v, want %v", err, ErrGateShutdown)
	}
}

func TestEnhancedAddressGateShutdown(t *testing.T) {
	config := DefaultAddressGateConfig()
	gate, err := NewEnhancedAddressGate(config)
	if err != nil {
		t.Fatalf("NewEnhancedAddressGate() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err = gate.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}

	// Subsequent acquisitions should fail
	_, err = gate.Acquire(context.Background(), "ethereum", "0x123")
	if err != ErrGateShutdown {
		t.Errorf("Acquire() after shutdown = %v, want %v", err, ErrGateShutdown)
	}
}

func TestAddressGateConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *AddressGateConfig
		wantErr bool
	}{
		{
			name:    "valid config",
			config:  DefaultAddressGateConfig(),
			wantErr: false,
		},
		{
			name: "invalid MaxPerAddr",
			config: &AddressGateConfig{
				MaxPerAddr:      0,
				GlobalCap:       100,
				LockTimeout:     30 * time.Second,
				CleanupInterval: 5 * time.Minute,
			},
			wantErr: true,
		},
		{
			name: "invalid GlobalCap",
			config: &AddressGateConfig{
				MaxPerAddr:      10,
				GlobalCap:       0,
				LockTimeout:     30 * time.Second,
				CleanupInterval: 5 * time.Minute,
			},
			wantErr: true,
		},
		{
			name: "invalid LockTimeout",
			config: &AddressGateConfig{
				MaxPerAddr:      10,
				GlobalCap:       100,
				LockTimeout:     0,
				CleanupInterval: 5 * time.Minute,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
