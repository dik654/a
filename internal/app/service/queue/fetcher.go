package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// Fetcher는 작업을 가져와서 워커에게 분배하는 구조체입니다.
type Fetcher struct {
	taskRepo      *repository.TaskRepository
	workers       []*Worker
	logger        logger.Logger
	stopCh        chan struct{}
	wg            sync.WaitGroup
	running       bool
	mu            sync.RWMutex
	fetchInterval time.Duration
	batchSize     int
}

// NewFetcher는 새로운 Fetcher를 생성합니다.
func NewFetcher(
	taskRepo *repository.TaskRepository,
	workers []*Worker,
	logger logger.Logger,
) (*Fetcher, error) {
	if taskRepo == nil {
		return nil, fmt.Errorf("TaskRepository가 nil입니다")
	}
	if len(workers) == 0 {
		return nil, fmt.Errorf("워커가 없습니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &Fetcher{
		taskRepo:      taskRepo,
		workers:       workers,
		logger:        logger,
		stopCh:        make(chan struct{}),
		fetchInterval: 1 * time.Second,
		batchSize:     10,
	}, nil
}

// Start는 Fetcher를 시작합니다.
func (f *Fetcher) Start(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.running {
		return fmt.Errorf("Fetcher가 이미 실행 중입니다")
	}

	f.running = true
	f.stopCh = make(chan struct{})

	f.logger.Info("Fetcher 시작", map[string]interface{}{
		"worker_count":   len(f.workers),
		"fetch_interval": f.fetchInterval,
		"batch_size":     f.batchSize,
	})

	f.wg.Add(1)
	go f.run(ctx)

	return nil
}

// Stop은 Fetcher를 중지합니다.
func (f *Fetcher) Stop() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.running {
		return fmt.Errorf("Fetcher가 실행 중이 아닙니다")
	}

	f.logger.Info("Fetcher 중지 요청", nil)

	close(f.stopCh)
	f.running = false

	// Fetcher가 완전히 중지될 때까지 대기
	f.wg.Wait()

	f.logger.Info("Fetcher 중지 완료", nil)

	return nil
}

// run은 Fetcher의 메인 루프입니다.
func (f *Fetcher) run(ctx context.Context) {
	defer f.wg.Done()

	f.logger.Info("Fetcher 메인 루프 시작", nil)

	ticker := time.NewTicker(f.fetchInterval)
	defer ticker.Stop()

	for {
		select {
		case <-f.stopCh:
			f.logger.Info("Fetcher 중지 신호 수신", nil)
			return
		case <-ctx.Done():
			f.logger.Info("컨텍스트 취소됨", nil)
			return
		case <-ticker.C:
			// 작업 가져오기 및 분배
			if err := f.fetchAndDistributeTasks(ctx); err != nil {
				f.logger.Error("작업 가져오기 및 분배 실패", err, nil)
			}
		}
	}
}

// fetchAndDistributeTasks는 작업을 가져와서 워커에게 분배합니다.
func (f *Fetcher) fetchAndDistributeTasks(ctx context.Context) error {
	// 대기 중인 작업 조회
	tasks, err := f.taskRepo.GetPendingTasks(ctx, f.batchSize)
	if err != nil {
		return fmt.Errorf("대기 중인 작업 조회 실패: %w", err)
	}

	if len(tasks) == 0 {
		// 처리할 작업이 없음
		return nil
	}

	f.logger.Debug("작업 가져오기 완료", map[string]interface{}{
		"task_count": len(tasks),
	})

	// 워커에게 작업 분배
	return f.distributeTasksToWorkers(ctx, tasks)
}

// distributeTasksToWorkers는 작업을 워커에게 분배합니다.
func (f *Fetcher) distributeTasksToWorkers(ctx context.Context, tasks []*repository.Task) error {
	// 사용 가능한 워커 찾기
	availableWorkers := f.getAvailableWorkers()
	if len(availableWorkers) == 0 {
		f.logger.Warn("사용 가능한 워커가 없음", map[string]interface{}{
			"task_count": len(tasks),
		})
		return nil
	}

	// 작업을 워커에게 라운드 로빈으로 분배
	for i, task := range tasks {
		// PENDING 상태인 작업만 처리
		if task.Status != repository.TaskStatusPending {
			f.logger.Debug("작업 분배 건너뛰기 (PENDING 상태 아님)", map[string]interface{}{
				"task_id":     task.ID,
				"task_status": task.Status.String(),
			})
			continue
		}

		workerIndex := i % len(availableWorkers)
		worker := availableWorkers[workerIndex]

		f.logger.Debug("작업을 워커에게 분배", map[string]interface{}{
			"task_id":   task.ID,
			"worker_id": worker.GetID(),
		})

		// 워커가 실행 중인지 확인
		if !worker.IsRunning() {
			f.logger.Warn("워커가 실행 중이 아님", map[string]interface{}{
				"task_id":   task.ID,
				"worker_id": worker.GetID(),
			})
			continue
		}

		// 작업을 워커의 채널로 전송 (실제 구현에서는 채널 사용)
		// 여기서는 직접 처리하도록 시뮬레이션
		go func(w *Worker, t *repository.Task) {
			if err := w.processTask(ctx, t); err != nil {
				f.logger.Error("워커 작업 처리 실패", err, map[string]interface{}{
					"task_id":   t.ID,
					"worker_id": w.GetID(),
				})
			}
		}(worker, task)
	}

	return nil
}

// getAvailableWorkers는 사용 가능한 워커 목록을 반환합니다.
func (f *Fetcher) getAvailableWorkers() []*Worker {
	var availableWorkers []*Worker

	for _, worker := range f.workers {
		if worker.IsRunning() {
			availableWorkers = append(availableWorkers, worker)
		}
	}

	return availableWorkers
}

// SetFetchInterval은 가져오기 간격을 설정합니다.
func (f *Fetcher) SetFetchInterval(interval time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fetchInterval = interval
}

// SetBatchSize는 배치 크기를 설정합니다.
func (f *Fetcher) SetBatchSize(size int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.batchSize = size
}

// GetWorkerCount는 워커 수를 반환합니다.
func (f *Fetcher) GetWorkerCount() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.workers)
}

// GetAvailableWorkerCount는 사용 가능한 워커 수를 반환합니다.
func (f *Fetcher) GetAvailableWorkerCount() int {
	return len(f.getAvailableWorkers())
}

// IsRunning은 Fetcher가 실행 중인지 확인합니다.
func (f *Fetcher) IsRunning() bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.running
}

// GetStats는 Fetcher 통계를 반환합니다.
func (f *Fetcher) GetStats() *FetcherStats {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return &FetcherStats{
		Running:              f.running,
		WorkerCount:          len(f.workers),
		AvailableWorkerCount: len(f.getAvailableWorkers()),
		FetchInterval:        f.fetchInterval,
		BatchSize:            f.batchSize,
	}
}

// FetcherStats는 Fetcher 통계를 나타내는 구조체입니다.
type FetcherStats struct {
	Running              bool          `json:"running"`
	WorkerCount          int           `json:"worker_count"`
	AvailableWorkerCount int           `json:"available_worker_count"`
	FetchInterval        time.Duration `json:"fetch_interval"`
	BatchSize            int           `json:"batch_size"`
}
