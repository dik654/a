package repository

import (
	"testing"
	"time"
)

func TestDefaultTransactionMetricsRecordTransactionDuration(t *testing.T) {
	metrics := NewDefaultTransactionMetrics()

	// Record some transactions
	metrics.RecordTransactionDuration("insert", 100*time.Millisecond, true)
	metrics.RecordTransactionDuration("insert", 200*time.Millisecond, true)
	metrics.RecordTransactionDuration("insert", 150*time.Millisecond, false)
	metrics.RecordTransactionDuration("update", 50*time.Millisecond, true)

	// Test insert operation stats
	insertStats := metrics.GetTransactionStats("insert")
	if insertStats.Operation != "insert" {
		t.Errorf("Operation = %v, want insert", insertStats.Operation)
	}
	if insertStats.Count != 3 {
		t.Errorf("Count = %v, want 3", insertStats.Count)
	}
	if insertStats.Successes != 2 {
		t.Errorf("Successes = %v, want 2", insertStats.Successes)
	}
	if insertStats.Failures != 1 {
		t.Errorf("Failures = %v, want 1", insertStats.Failures)
	}
	if insertStats.AverageDuration != 150*time.Millisecond {
		t.Errorf("AverageDuration = %v, want %v", insertStats.AverageDuration, 150*time.Millisecond)
	}
	if insertStats.MinDuration != 100*time.Millisecond {
		t.Errorf("MinDuration = %v, want %v", insertStats.MinDuration, 100*time.Millisecond)
	}
	if insertStats.MaxDuration != 200*time.Millisecond {
		t.Errorf("MaxDuration = %v, want %v", insertStats.MaxDuration, 200*time.Millisecond)
	}

	// Test update operation stats
	updateStats := metrics.GetTransactionStats("update")
	if updateStats.Count != 1 {
		t.Errorf("Update Count = %v, want 1", updateStats.Count)
	}
	if updateStats.Successes != 1 {
		t.Errorf("Update Successes = %v, want 1", updateStats.Successes)
	}
}

func TestDefaultTransactionMetricsRecordConnectionPoolStats(t *testing.T) {
	metrics := NewDefaultTransactionMetrics()

	metrics.RecordConnectionPoolStats(5, 10)

	stats := metrics.GetConnectionPoolStats()
	if stats.ActiveConnections != 5 {
		t.Errorf("ActiveConnections = %v, want 5", stats.ActiveConnections)
	}
	if stats.IdleConnections != 10 {
		t.Errorf("IdleConnections = %v, want 10", stats.IdleConnections)
	}
	if stats.TotalConnections != 15 {
		t.Errorf("TotalConnections = %v, want 15", stats.TotalConnections)
	}
	if stats.LastUpdated.IsZero() {
		t.Error("LastUpdated should not be zero")
	}
}

func TestDefaultTransactionMetricsRecordTransactionRetry(t *testing.T) {
	metrics := NewDefaultTransactionMetrics()

	metrics.RecordTransactionRetry("insert", 2)
	metrics.RecordTransactionRetry("insert", 1)
	metrics.RecordTransactionRetry("update", 3)

	insertStats := metrics.GetTransactionStats("insert")
	if insertStats.RetryCount != 3 {
		t.Errorf("Insert RetryCount = %v, want 3", insertStats.RetryCount)
	}

	updateStats := metrics.GetTransactionStats("update")
	if updateStats.RetryCount != 3 {
		t.Errorf("Update RetryCount = %v, want 3", updateStats.RetryCount)
	}
}

func TestDefaultTransactionMetrics_GetAllOperationStats(t *testing.T) {
	metrics := NewDefaultTransactionMetrics()

	// Record some operations
	metrics.RecordTransactionDuration("insert", 100*time.Millisecond, true)
	metrics.RecordTransactionDuration("update", 50*time.Millisecond, true)
	metrics.RecordTransactionDuration("delete", 25*time.Millisecond, false)

	allStats := metrics.GetAllOperationStats()

	expectedOps := []string{"insert", "update", "delete"}
	if len(allStats) != len(expectedOps) {
		t.Errorf("Expected %d operations, got %d", len(expectedOps), len(allStats))
	}

	for _, op := range expectedOps {
		if _, exists := allStats[op]; !exists {
			t.Errorf("Operation %s not found in stats", op)
		}
	}
}

func TestDefaultTransactionMetricsMemoryLimit(t *testing.T) {
	metrics := NewDefaultTransactionMetrics()

	// Record more than 1000 measurements to test memory limit
	for i := 0; i < 1200; i++ {
		metrics.RecordTransactionDuration("insert", time.Duration(i)*time.Millisecond, true)
	}

	stats := metrics.GetTransactionStats("insert")
	if stats.Count > 1000 {
		t.Errorf("Count = %v, should not exceed 1000 due to memory limit", stats.Count)
	}
}

func TestTransactionStats_CalculateSuccessRate(t *testing.T) {
	tests := []struct {
		name         string
		successes    int
		failures     int
		expectedRate float64
	}{
		{
			name:         "100% success rate",
			successes:    10,
			failures:     0,
			expectedRate: 100.0,
		},
		{
			name:         "50% success rate",
			successes:    5,
			failures:     5,
			expectedRate: 50.0,
		},
		{
			name:         "0% success rate",
			successes:    0,
			failures:     10,
			expectedRate: 0.0,
		},
		{
			name:         "no transactions",
			successes:    0,
			failures:     0,
			expectedRate: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stats := &TransactionStats{
				Successes: tt.successes,
				Failures:  tt.failures,
			}
			stats.CalculateSuccessRate()

			if stats.SuccessRate != tt.expectedRate {
				t.Errorf("SuccessRate = %v, want %v", stats.SuccessRate, tt.expectedRate)
			}
		})
	}
}

func TestNoOpTransactionMetrics(t *testing.T) {
	metrics := NewNoOpTransactionMetrics()

	// These should not panic or cause any issues
	metrics.RecordTransactionDuration("insert", 100*time.Millisecond, true)
	metrics.RecordConnectionPoolStats(5, 10)
	metrics.RecordTransactionRetry("insert", 2)

	// No way to verify the no-op behavior other than ensuring no panics
}

func TestDefaultTransactionMetrics_ConcurrentAccess(t *testing.T) {
	metrics := NewDefaultTransactionMetrics()

	// Test concurrent access to ensure thread safety
	done := make(chan bool, 2)

	go func() {
		for i := 0; i < 100; i++ {
			metrics.RecordTransactionDuration("insert", time.Duration(i)*time.Millisecond, true)
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			metrics.RecordConnectionPoolStats(i, i*2)
			_ = metrics.GetTransactionStats("insert")
		}
		done <- true
	}()

	// Wait for both goroutines to complete
	<-done
	<-done

	// Verify final state
	stats := metrics.GetTransactionStats("insert")
	if stats.Count != 100 {
		t.Errorf("Expected 100 transactions, got %d", stats.Count)
	}
}
