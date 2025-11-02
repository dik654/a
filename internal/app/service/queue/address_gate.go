package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// AddressGate는 동일한 (network, fromAddress) 조합에 대한 동시 접근을 제어하는 구조체입니다.
type AddressGate struct {
	mutexes     map[string]*sync.Mutex
	lastUsed    map[string]time.Time
	lockedBy    map[string]string // key -> "task_id:worker_id" 형식으로 현재 락을 보유한 작업 추적
	mu          sync.RWMutex
	logger      logger.Logger
	cleanupTick *time.Ticker
	stopCh      chan struct{}
}

// NewAddressGate는 새로운 AddressGate를 생성합니다.
func NewAddressGate(logger logger.Logger) (*AddressGate, error) {
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	gate := &AddressGate{
		mutexes:  make(map[string]*sync.Mutex),
		lastUsed: make(map[string]time.Time),
		lockedBy: make(map[string]string),
		logger:   logger,
		stopCh:   make(chan struct{}),
	}

	// 주기적 정리 시작 (5분마다)
	gate.cleanupTick = time.NewTicker(5 * time.Minute)
	go gate.startCleanup()

	return gate, nil
}

// Acquire는 지정된 network와 fromAddress에 대한 락을 획득합니다.
// taskInfo는 "task_id:worker_id" 형식의 문자열입니다.
func (g *AddressGate) Acquire(ctx context.Context, network, fromAddress string, taskInfo string) error {
	key := fmt.Sprintf("%s:%s", network, fromAddress)

	g.mu.Lock()
	mutex, exists := g.mutexes[key]
	if !exists {
		mutex = &sync.Mutex{}
		g.mutexes[key] = mutex
	}
	g.lastUsed[key] = time.Now()
	currentLockedBy, isLocked := g.lockedBy[key]
	g.mu.Unlock()

	// 다른 작업이 락을 보유 중인 경우 대기 상태 로그
	if isLocked {
		g.logger.Info("주소 게이트 락 대기 중", map[string]interface{}{
			"network":        network,
			"from_address":   fromAddress,
			"key":            key,
			"current_locked": currentLockedBy,
			"waiting_task":   taskInfo,
			"timestamp":      time.Now(),
		})
	}

	// 락 획득 시도
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		mutex.Lock()
	}

	// 락 획득 후 상태 업데이트
	g.mu.Lock()
	g.lockedBy[key] = taskInfo
	g.mu.Unlock()

	g.logger.Info("주소 게이트 락 획득 완료", map[string]interface{}{
		"network":      network,
		"from_address": fromAddress,
		"key":          key,
		"task_info":    taskInfo,
		"timestamp":    time.Now(),
	})

	return nil
}

// Release는 지정된 network와 fromAddress에 대한 락을 해제합니다.
// taskInfo는 "task_id:worker_id" 형식의 문자열입니다.
func (g *AddressGate) Release(ctx context.Context, network, fromAddress string, taskInfo string) error {
	key := fmt.Sprintf("%s:%s", network, fromAddress)

	g.mu.RLock()
	mutex, exists := g.mutexes[key]
	currentLockedBy := g.lockedBy[key]
	g.mu.RUnlock()

	if !exists {
		g.logger.Warn("해제할 락이 존재하지 않음", map[string]interface{}{
			"network":      network,
			"from_address": fromAddress,
			"key":          key,
		})
		return fmt.Errorf("락이 존재하지 않습니다: %s", key)
	}

	mutex.Unlock()

	// 락 해제 후 상태 업데이트
	g.mu.Lock()
	delete(g.lockedBy, key)
	g.mu.Unlock()

	g.logger.Info("주소 게이트 락 해제 완료", map[string]interface{}{
		"network":       network,
		"from_address":  fromAddress,
		"key":           key,
		"task_info":     taskInfo,
		"previous_lock": currentLockedBy,
		"timestamp":     time.Now(),
	})

	return nil
}

// startCleanup은 주기적으로 사용하지 않는 락을 정리합니다.
func (g *AddressGate) startCleanup() {
	for {
		select {
		case <-g.cleanupTick.C:
			g.cleanupUnusedLocks()
		case <-g.stopCh:
			g.cleanupTick.Stop()
			return
		}
	}
}

// cleanupUnusedLocks는 10분 이상 사용되지 않은 락을 정리합니다.
func (g *AddressGate) cleanupUnusedLocks() {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-10 * time.Minute)

	var keysToDelete []string
	for key, lastUsed := range g.lastUsed {
		if lastUsed.Before(cutoff) {
			keysToDelete = append(keysToDelete, key)
		}
	}

	for _, key := range keysToDelete {
		delete(g.mutexes, key)
		delete(g.lastUsed, key)
		delete(g.lockedBy, key)
	}

	if len(keysToDelete) > 0 {
		g.logger.Debug("사용하지 않는 락 정리 완료", map[string]interface{}{
			"cleaned_count":   len(keysToDelete),
			"remaining_count": len(g.mutexes),
		})
	}
}

// Close는 AddressGate를 종료하고 리소스를 정리합니다.
func (g *AddressGate) Close() {
	close(g.stopCh)
}

// GetActiveLocks는 현재 활성화된 락의 개수를 반환합니다.
func (g *AddressGate) GetActiveLocks() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.mutexes)
}

// Cleanup은 사용되지 않는 락을 정리합니다.
func (g *AddressGate) Cleanup() {
	g.mu.Lock()
	defer g.mu.Unlock()

	// 모든 락이 해제된 상태에서만 정리
	for key, mutex := range g.mutexes {
		// 락이 해제된 상태인지 확인
		if mutex.TryLock() {
			mutex.Unlock()
			delete(g.mutexes, key)
			g.logger.Debug("사용되지 않는 락 정리", map[string]interface{}{
				"key": key,
			})
		}
	}
}
