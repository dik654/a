package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/internal/app/service/blockchain"
	"new-fm-go-rpc/internal/app/service/blockchain/ethereum"
	"new-fm-go-rpc/internal/app/service/blockchain/filecoin"
	codevasp_service "new-fm-go-rpc/internal/app/service/codevasp"
	"new-fm-go-rpc/internal/app/service/interfaces"
)

// Service는 큐 서비스를 통합 관리하는 구조체입니다.
type Service struct {
	addressGate   *AddressGate
	router        interfaces.Router
	taskRepo      *repository.TaskRepository
	workers       []*Worker
	fetcher       *Fetcher
	logger        logger.Logger
	stopCh        chan struct{}
	wg            sync.WaitGroup
	running       bool
	mu            sync.RWMutex
	workerCount   int
	fetchInterval time.Duration
	batchSize     int

	// BlockListeners
	filecoinBlockListener blockchain.BlockListener
	ethereumBlockListener blockchain.BlockListener

	// 출금 완료 처리를 위한 의존성
	msigQueueRepo  *repository.MsigTransactionQueueRepository
	withdrawRepo   *repository.WithdrawTransactionRecordRepository
	codeVaspClient CodeVaspClient
	vaspRegistry   VaspRegistry // VASP 공개키 조회용
}

// VaspRegistry는 VASP 정보를 조회하는 인터페이스입니다.
type VaspRegistry interface {
	LookupVaspByAddress(ctx context.Context, currency, address, network string) (vaspInfo interface{}, err error)
	LookupVaspByEntityID(entityID string) (vaspInfo interface{}, err error)
}

// CodeVaspClient는 CodeVASP 서비스의 필요한 메서드를 정의하는 인터페이스입니다.
type CodeVaspClient interface {
	ReportTransferResult(ctx context.Context, transferID, txid, vout, remotePublicKey string) (interface{}, error)
}

// CodeVaspServiceAdapter는 codevasp.CodeVaspService를 CodeVaspClient 인터페이스로 어댑트합니다.
type CodeVaspServiceAdapter struct {
	service ConcreteCodeVaspService
}

// ConcreteCodeVaspService는 실제 CodeVaspService의 메서드 시그니처를 정의합니다.
type ConcreteCodeVaspService interface {
	ReportTransferResult(ctx context.Context, transferID, txid, vout, remotePublicKey string) (*codevasp_service.ReportTransferResultResponse, error)
}

// NewCodeVaspServiceAdapter는 새로운 어댑터를 생성합니다.
func NewCodeVaspServiceAdapter(service ConcreteCodeVaspService) *CodeVaspServiceAdapter {
	return &CodeVaspServiceAdapter{service: service}
}

// ReportTransferResult는 CodeVaspClient 인터페이스를 구현합니다.
func (a *CodeVaspServiceAdapter) ReportTransferResult(ctx context.Context, transferID, txid, vout, remotePublicKey string) (interface{}, error) {
	return a.service.ReportTransferResult(ctx, transferID, txid, vout, remotePublicKey)
}

// NewService는 새로운 Queue Service를 생성합니다.
func NewService(
	filecoinPreflight *filecoin.Preflight,
	filecoinExecutor *filecoin.Executor,
	filecoinFinalizer *filecoin.Finalizer,
	filecoinBlockListener blockchain.BlockListener,
	ethereumPreflight *ethereum.Preflight,
	ethereumExecutor *ethereum.Executor,
	ethereumFinalizer *ethereum.Finalizer,
	ethereumBlockListener blockchain.BlockListener,
	taskRepo *repository.TaskRepository,
	msigQueueRepo *repository.MsigTransactionQueueRepository,
	withdrawRepo *repository.WithdrawTransactionRecordRepository,
	codeVaspClient CodeVaspClient,
	vaspRegistry VaspRegistry,
	logger logger.Logger,
) (*Service, error) {
	if taskRepo == nil {
		return nil, fmt.Errorf("TaskRepository가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	// AddressGate 생성
	addressGate, err := NewAddressGate(logger)
	if err != nil {
		return nil, fmt.Errorf("AddressGate 생성 실패: %w", err)
	}

	// Router 생성
	router, err := NewRouterImpl(
		filecoinPreflight,
		filecoinExecutor,
		filecoinFinalizer,
		ethereumPreflight,
		ethereumExecutor,
		ethereumFinalizer,
		logger,
	)
	if err != nil {
		return nil, fmt.Errorf("Router 생성 실패: %w", err)
	}

	return &Service{
		addressGate:   addressGate,
		router:        router,
		taskRepo:      taskRepo,
		logger:        logger,
		stopCh:        make(chan struct{}),
		workerCount:   5, // 기본 워커 수
		fetchInterval: 1 * time.Second,
		batchSize:     10,

		// BlockListeners
		filecoinBlockListener: filecoinBlockListener,
		ethereumBlockListener: ethereumBlockListener,

		// 출금 완료 처리를 위한 의존성
		msigQueueRepo:  msigQueueRepo,
		withdrawRepo:   withdrawRepo,
		codeVaspClient: codeVaspClient,
		vaspRegistry:   vaspRegistry,
	}, nil
}

// Start는 Queue Service를 시작합니다.
func (s *Service) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("Queue Service가 이미 실행 중입니다")
	}

	s.running = true
	s.stopCh = make(chan struct{})

	s.logger.Info("Queue Service 시작", map[string]interface{}{
		"worker_count":   s.workerCount,
		"fetch_interval": s.fetchInterval,
		"batch_size":     s.batchSize,
	})

	// 워커 생성 및 시작
	if err := s.startWorkers(ctx); err != nil {
		s.running = false
		return fmt.Errorf("워커 시작 실패: %w", err)
	}

	// Fetcher 생성 및 시작 (비활성화: Worker 메인 루프가 직접 작업을 가져옴)
	// if err := s.startFetcher(ctx); err != nil {
	// 	s.stopWorkers()
	// 	s.running = false
	// 	return fmt.Errorf("Fetcher 시작 실패: %w", err)
	// }

	// BlockListener 시작
	if err := s.startBlockListeners(ctx); err != nil {
		// s.stopFetcher() // Fetcher 비활성화됨
		s.stopWorkers()
		s.running = false
		return fmt.Errorf("BlockListener 시작 실패: %w", err)
	}

	s.logger.Info("Queue Service 시작 완료", map[string]interface{}{
		"worker_count": len(s.workers),
	})

	return nil
}

// Stop은 Queue Service를 중지합니다.
func (s *Service) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return fmt.Errorf("Queue Service가 실행 중이 아닙니다")
	}

	s.logger.Info("Queue Service 중지 요청", nil)

	// BlockListener 중지
	s.stopBlockListeners()

	// Fetcher 중지
	if s.fetcher != nil {
		if err := s.fetcher.Stop(); err != nil {
			s.logger.Error("Fetcher 중지 실패", err, nil)
		}
	}

	// 워커 중지
	s.stopWorkers()

	// AddressGate 정리
	if s.addressGate != nil {
		s.addressGate.Close()
	}

	s.running = false

	s.logger.Info("Queue Service 중지 완료", nil)

	return nil
}

// startWorkers는 워커들을 생성하고 시작합니다.
func (s *Service) startWorkers(ctx context.Context) error {
	s.workers = make([]*Worker, s.workerCount)

	for i := 0; i < s.workerCount; i++ {
		worker, err := NewWorker(i+1, s.addressGate, s.router, s.taskRepo, s.logger)
		if err != nil {
			return fmt.Errorf("워커 %d 생성 실패: %w", i+1, err)
		}

		if err := worker.Start(ctx); err != nil {
			return fmt.Errorf("워커 %d 시작 실패: %w", i+1, err)
		}

		s.workers[i] = worker
	}

	s.logger.Info("모든 워커 시작 완료", map[string]interface{}{
		"worker_count": len(s.workers),
	})

	return nil
}

// stopWorkers는 모든 워커를 중지합니다.
func (s *Service) stopWorkers() {
	if len(s.workers) == 0 {
		return
	}

	// 워커들을 병렬로 중지 시도
	type workerResult struct {
		id    int
		err   error
		index int
	}
	resultChan := make(chan workerResult, len(s.workers))

	for i, worker := range s.workers {
		if worker != nil {
			go func(idx int, w *Worker) {
				err := w.Stop()
				resultChan <- workerResult{
					id:    w.GetID(),
					err:   err,
					index: idx,
				}
			}(i, worker)
		}
	}

	// 결과 수집 (최대 15초 대기)
	timeout := time.After(15 * time.Second)
	completed := 0
	total := len(s.workers)

	for completed < total {
		select {
		case result := <-resultChan:
			completed++
			if result.err != nil {
				s.logger.Error("워커 중지 실패", result.err, map[string]interface{}{
					"worker_id": result.id,
					"index":     result.index,
				})
			}
		case <-timeout:
			s.logger.Warn("워커 중지 타임아웃", map[string]interface{}{
				"completed": completed,
				"total":     total,
			})
			// 타임아웃이 발생해도 계속 진행
			goto done
		}
	}

done:

	s.workers = nil
}

// startFetcher는 Fetcher를 생성하고 시작합니다.
func (s *Service) startFetcher(ctx context.Context) error {
	fetcher, err := NewFetcher(s.taskRepo, s.workers, s.logger)
	if err != nil {
		return fmt.Errorf("Fetcher 생성 실패: %w", err)
	}

	fetcher.SetFetchInterval(s.fetchInterval)
	fetcher.SetBatchSize(s.batchSize)

	if err := fetcher.Start(ctx); err != nil {
		return fmt.Errorf("Fetcher 시작 실패: %w", err)
	}

	s.fetcher = fetcher

	s.logger.Info("Fetcher 시작 완료", nil)

	return nil
}

// SetWorkerCount는 워커 수를 설정합니다.
func (s *Service) SetWorkerCount(count int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("서비스가 실행 중일 때는 워커 수를 변경할 수 없습니다")
	}

	if count <= 0 {
		return fmt.Errorf("워커 수는 0보다 커야 합니다")
	}

	s.workerCount = count
	s.logger.Info("워커 수 설정", map[string]interface{}{
		"worker_count": count,
	})

	return nil
}

// SetFetchInterval은 가져오기 간격을 설정합니다.
func (s *Service) SetFetchInterval(interval time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if interval <= 0 {
		return fmt.Errorf("가져오기 간격은 0보다 커야 합니다")
	}

	s.fetchInterval = interval

	if s.fetcher != nil {
		s.fetcher.SetFetchInterval(interval)
	}

	s.logger.Info("가져오기 간격 설정", map[string]interface{}{
		"fetch_interval": interval,
	})

	return nil
}

// SetBatchSize는 배치 크기를 설정합니다.
func (s *Service) SetBatchSize(size int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if size <= 0 {
		return fmt.Errorf("배치 크기는 0보다 커야 합니다")
	}

	s.batchSize = size

	if s.fetcher != nil {
		s.fetcher.SetBatchSize(size)
	}

	s.logger.Info("배치 크기 설정", map[string]interface{}{
		"batch_size": size,
	})

	return nil
}

// IsRunning은 서비스가 실행 중인지 확인합니다.
func (s *Service) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// GetStats는 서비스 통계를 반환합니다.
func (s *Service) GetStats() *ServiceStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := &ServiceStats{
		Running:              s.running,
		WorkerCount:          len(s.workers),
		AvailableWorkerCount: 0,
		FetchInterval:        s.fetchInterval,
		BatchSize:            s.batchSize,
		ActiveLocks:          s.addressGate.GetActiveLocks(),
	}

	if s.fetcher != nil {
		fetcherStats := s.fetcher.GetStats()
		stats.AvailableWorkerCount = fetcherStats.AvailableWorkerCount
	}

	return stats
}

// GetWorkerStats는 워커별 통계를 반환합니다.
func (s *Service) GetWorkerStats() []WorkerStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var workerStats []WorkerStats
	for _, worker := range s.workers {
		if worker != nil {
			workerStats = append(workerStats, WorkerStats{
				ID:      worker.GetID(),
				Running: worker.IsRunning(),
			})
		}
	}

	return workerStats
}

// GetWorkerCount는 워커 수를 반환합니다.
func (s *Service) GetWorkerCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.workers)
}

// GetWorkerStatuses는 워커 상태 목록을 반환합니다.
func (s *Service) GetWorkerStatuses() []WorkerStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var statuses []WorkerStatus
	for _, worker := range s.workers {
		if worker != nil {
			statuses = append(statuses, WorkerStatus{
				ID:             worker.GetID(),
				Running:        worker.IsRunning(),
				TasksProcessed: worker.GetTasksProcessed(),
				TasksFailed:    worker.GetTasksFailed(),
			})
		}
	}

	return statuses
}

// ServiceStats는 서비스 통계를 나타내는 구조체입니다.
type ServiceStats struct {
	Running              bool          `json:"running"`
	WorkerCount          int           `json:"worker_count"`
	AvailableWorkerCount int           `json:"available_worker_count"`
	FetchInterval        time.Duration `json:"fetch_interval"`
	BatchSize            int           `json:"batch_size"`
	ActiveLocks          int           `json:"active_locks"`
}

// WorkerStats는 워커 통계를 나타내는 구조체입니다.
type WorkerStats struct {
	ID      int  `json:"id"`
	Running bool `json:"running"`
}

// WorkerStatus는 워커 상태를 나타내는 구조체입니다.
type WorkerStatus struct {
	ID             int  `json:"id"`
	Running        bool `json:"running"`
	TasksProcessed int  `json:"tasks_processed"`
	TasksFailed    int  `json:"tasks_failed"`
}

// startBlockListeners는 BlockListener들을 시작합니다.
func (s *Service) startBlockListeners(ctx context.Context) error {
	s.logger.Info("BlockListener 시작", nil)

	// Filecoin BlockListener 시작
	if s.filecoinBlockListener != nil {
		if err := s.filecoinBlockListener.Start(ctx); err != nil {
			return fmt.Errorf("Filecoin BlockListener 시작 실패: %w", err)
		}
		s.logger.Info("Filecoin BlockListener 시작 완료", nil)
	}

	// Ethereum BlockListener 시작
	if s.ethereumBlockListener != nil {
		if err := s.ethereumBlockListener.Start(ctx); err != nil {
			// Filecoin BlockListener 중지
			if s.filecoinBlockListener != nil {
				s.filecoinBlockListener.Stop()
			}
			return fmt.Errorf("Ethereum BlockListener 시작 실패: %w", err)
		}
		s.logger.Info("Ethereum BlockListener 시작 완료", nil)
	}

	// BlockWatcher 콜백 등록
	s.setupBlockWatchers(ctx)

	return nil
}

// setupBlockWatchers는 BlockListener에 확정 블록 처리 콜백을 등록합니다.
func (s *Service) setupBlockWatchers(ctx context.Context) {
	// Filecoin BlockListener 콜백 등록
	if s.filecoinBlockListener != nil {
		// 매 폴링마다 이미 확정된 작업을 즉시 처리
		if filListener, ok := s.filecoinBlockListener.(*filecoin.BlockListener); ok {
			filListener.SetProcessConfirmedTasksCallback(func(currentBlockHeight uint64) error {
				return s.processConfirmedTasks(ctx, "FIL", currentBlockHeight)
			})
		}

		// 필요 시 특정 블록에 트리거할 Watcher도 등록 가능 (0은 최초 1회 실행 후 제거됨)
		s.filecoinBlockListener.RegisterWatcher(0, func(currentBlockHeight uint64) error {
			return s.processConfirmedTasks(ctx, "FIL", currentBlockHeight)
		})
		s.logger.Info("Filecoin BlockWatcher 콜백 등록 완료", nil)
	}

	// Ethereum BlockListener 콜백 등록
	if s.ethereumBlockListener != nil {
		// 이미 확정된 작업들을 처리하는 콜백 설정
		if ethListener, ok := s.ethereumBlockListener.(*ethereum.BlockListener); ok {
			ethListener.SetProcessConfirmedTasksCallback(func(currentBlockHeight uint64) error {
				return s.processConfirmedTasks(ctx, "ETH", currentBlockHeight)
			})
		}

		s.ethereumBlockListener.RegisterWatcher(0, func(currentBlockHeight uint64) error {
			return s.processConfirmedTasks(ctx, "ETH", currentBlockHeight)
		})
		s.logger.Info("Ethereum BlockWatcher 콜백 등록 완료", nil)
	}
}

// stopBlockListeners는 BlockListener들을 중지합니다.
func (s *Service) stopBlockListeners() {
	s.logger.Info("BlockListener 중지", nil)

	// Ethereum BlockListener 중지
	if s.ethereumBlockListener != nil {
		if err := s.ethereumBlockListener.Stop(); err != nil {
			s.logger.Error("Ethereum BlockListener 중지 실패", err, nil)
		}
	}

	// Filecoin BlockListener 중지
	if s.filecoinBlockListener != nil {
		if err := s.filecoinBlockListener.Stop(); err != nil {
			s.logger.Error("Filecoin BlockListener 중지 실패", err, nil)
		}
	}

	s.logger.Info("BlockListener 중지 완료", nil)
}

// RegisterBlockWatcher는 특정 블록에 대한 Watcher를 등록합니다.
func (s *Service) RegisterBlockWatcher(network string, targetBlockHeight uint64, callback blockchain.WatcherCallback) error {
	switch network {
	case "FIL":
		if s.filecoinBlockListener != nil {
			s.filecoinBlockListener.RegisterWatcher(targetBlockHeight, callback)
			return nil
		}
		return fmt.Errorf("Filecoin BlockListener가 설정되지 않았습니다")
	case "ETH":
		if s.ethereumBlockListener != nil {
			s.ethereumBlockListener.RegisterWatcher(targetBlockHeight, callback)
			return nil
		}
		return fmt.Errorf("Ethereum BlockListener가 설정되지 않았습니다")
	default:
		return fmt.Errorf("지원하지 않는 네트워크: %s", network)
	}
}

// stopFetcher는 Fetcher를 중지합니다.
func (s *Service) stopFetcher() {
	if s.fetcher != nil {
		if err := s.fetcher.Stop(); err != nil {
			s.logger.Error("Fetcher 중지 실패", err, nil)
		}
	}
}

// processConfirmedTasks는 확정된 작업들을 처리합니다.
func (s *Service) processConfirmedTasks(ctx context.Context, network string, currentBlockHeight uint64) error {
	s.logger.Debug("processConfirmedTasks 호출됨", map[string]interface{}{
		"network":       network,
		"current_block": currentBlockHeight,
	})

	// 확정된 작업들 조회 (현재 블록 높이가 확정 블록보다 높거나 같은 작업들)
	tasks, err := s.taskRepo.GetTasksByConfirmBlock(ctx, network, currentBlockHeight)
	if err != nil {
		return fmt.Errorf("확정된 작업 조회 실패: %w", err)
	}

	if len(tasks) == 0 {
		return nil // 처리할 작업이 없음
	}

	s.logger.Info("확정된 작업 발견", map[string]interface{}{
		"network":         network,
		"current_block":   currentBlockHeight,
		"confirmed_tasks": len(tasks),
	})

	for _, task := range tasks {
		// Watching 상태가 아니거나 이미 완료된 작업은 건너뛰기
		if task.TaskStatus != repository.TaskStatusWatching {
			s.logger.Debug("확정된 작업 조회 결과에서 Watching이 아닌 작업 건너뛰기", map[string]interface{}{
				"task_id":     task.ID,
				"task_status": task.TaskStatus.String(),
			})
			continue
		}

		// 원자적으로 작업을 락하고 상태 확인
		lockedTask, err := s.taskRepo.GetAndLockWatchingTask(ctx, task.ID)
		if err != nil {
			s.logger.Error("작업 락 획득 실패", err, map[string]interface{}{
				"task_id": task.ID,
			})
			continue
		}

		if lockedTask == nil {
			// 작업이 이미 처리되었거나 상태가 변경됨 (예: done으로 변경됨)
			s.logger.Debug("작업이 이미 처리됨 (Watching 상태가 아님)", map[string]interface{}{
				"task_id":     task.ID,
				"task_status": task.TaskStatus.String(),
			})
			continue
		}

		// 락 후 상태 재확인 (done 상태가 아니어야 함)
		if lockedTask.TaskStatus != repository.TaskStatusWatching {
			s.logger.Warn("작업 상태가 락 후 변경됨", map[string]interface{}{
				"task_id":     lockedTask.ID,
				"task_status": lockedTask.TaskStatus.String(),
			})
			continue
		}

		// Router를 통해 적절한 Finalizer 가져오기
		_, _, finalizer, err := s.router.Route(lockedTask.TxNetwork, lockedTask.TxType.String())
		if err != nil {
			s.logger.Error("Router 라우팅 실패", err, map[string]interface{}{
				"task_id": lockedTask.ID,
				"network": lockedTask.TxNetwork,
			})
			continue
		}

		// Finalizer로 완료 처리
		if err := finalizer.FinalizeTransaction(ctx, lockedTask); err != nil {
			s.logger.Error("Finalizer 처리 실패", err, map[string]interface{}{
				"task_id": lockedTask.ID,
			})
			continue
		}

		// 출금 트랜잭션인 경우 추가 처리
		if err := s.handleWithdrawalCompletion(ctx, lockedTask); err != nil {
			s.logger.Error("출금 완료 처리 실패 (계속 진행)", err, map[string]interface{}{
				"task_id":   lockedTask.ID,
				"task_uuid": lockedTask.TxUUID,
			})
			// 출금 완료 처리 실패해도 트랜잭션은 완료되었으므로 계속 진행
		}

		// 작업 완료 처리 (이미 락된 상태이므로 안전)
		lockedTask.TaskStatus = repository.TaskStatusDone
		now := time.Now()
		lockedTask.CompletedAt = &now
		lockedTask.UpdatedAt = now

		updated, err := s.taskRepo.UpdateToDone(ctx, lockedTask)
		if err != nil {
			s.logger.Error("작업 완료 업데이트 실패", err, map[string]interface{}{
				"task_id": lockedTask.ID,
			})
			continue
		}
		if !updated {
			// 작업이 이미 done 또는 failed 상태였음 (다른 프로세스가 먼저 처리함)
			s.logger.Warn("작업이 이미 완료되었거나 실패하여 완료 업데이트되지 않음", map[string]interface{}{
				"task_id":   lockedTask.ID,
				"task_uuid": lockedTask.TxUUID,
			})
			continue
		}

		s.logger.Info("확정된 작업 처리 완료", map[string]interface{}{
			"task_id":       lockedTask.ID,
			"task_uuid":     lockedTask.TxUUID,
			"tx_hash":       *lockedTask.TxHash,
			"current_block": currentBlockHeight,
			"confirm_block": *lockedTask.ConfirmationBlock,
		})
	}

	return nil
}

// handleWithdrawalCompletion은 출금 트랜잭션 완료 후 추가 처리를 수행합니다.
// 1. msig_transaction_queue에서 tx_uuid로 조회하여 transfer_id 확인
// 2. transfer_id가 있으면 CodeVASP에 ReportTransferResult 호출
// 3. withdraw_transaction_records 업데이트 (confirmed_at, confirmed_tx_hash)
func (s *Service) handleWithdrawalCompletion(ctx context.Context, task *repository.Task) error {
	// 의존성이 없으면 스킵 (선택적 기능)
	if s.msigQueueRepo == nil || s.withdrawRepo == nil || s.codeVaspClient == nil {
		s.logger.Debug("출금 완료 처리 의존성이 없어 스킵", map[string]interface{}{
			"task_uuid": task.TxUUID,
		})
		return nil
	}

	// 1. msig_transaction_queue에서 tx_uuid로 조회
	msigQueue, err := s.msigQueueRepo.GetByTxUUID(ctx, task.TxUUID)
	if err != nil {
		// 큐에 없으면 멀티시그 트랜잭션이 아니므로 정상 (로그만 기록)
		s.logger.Debug("msig_transaction_queue에서 조회 실패 (멀티시그 트랜잭션 아님)", map[string]interface{}{
			"task_uuid": task.TxUUID,
			"error":     err.Error(),
		})
		return nil
	}

	// 2. transfer_id가 없으면 출금 트랜잭션이 아니므로 스킵
	if msigQueue.TransferID == "" {
		s.logger.Debug("transfer_id가 없어 출금 완료 처리 스킵", map[string]interface{}{
			"task_uuid": task.TxUUID,
		})
		return nil
	}

	s.logger.Info("출금 완료 처리 시작", map[string]interface{}{
		"task_uuid":   task.TxUUID,
		"transfer_id": msigQueue.TransferID,
		"network":     task.TxNetwork,
		"currency":    task.TxCurrency,
	})

	// 3. CodeVASP ReportTransferResult 호출
	// txid는 task.TxHash, vout은 "0" (UTXO 기반이 아니므로)
	txid := ""
	if task.TxHash != nil {
		txid = *task.TxHash
	}
	if txid == "" {
		s.logger.Warn("출금 완료 처리: tx_hash가 없음", map[string]interface{}{
			"task_uuid":   task.TxUUID,
			"transfer_id": msigQueue.TransferID,
		})
		return fmt.Errorf("tx_hash가 없어 CodeVASP ReportTransferResult 호출 불가")
	}

	// VASP 레지스트리에서 상대방 공개키 조회
	var remotePublicKey string
	if s.vaspRegistry != nil {
		// 출금 주소를 기반으로 VASP 정보 조회
		vaspInfo, err := s.vaspRegistry.LookupVaspByAddress(ctx, msigQueue.Currency, msigQueue.ToAddress, msigQueue.Network)
		if err != nil {
			s.logger.Warn("VASP 공개키 조회 실패, 기본값 사용", map[string]interface{}{
				"error":      err.Error(),
				"to_address": msigQueue.ToAddress,
				"network":    msigQueue.Network,
			})
			remotePublicKey = "8DJomhrvr0zD11+m3nwG3ZeO9OsSY8uLHdA7WgoaX0g=" // Fallback
		} else {
			// vaspInfo는 interface{}이므로 타입 단언 필요
			// VaspInfo 구조체는 external package이므로 구조만 알고 있음: {EntityID, PublicKey, UpdatedAt}
			if vi, ok := vaspInfo.(interface {
				GetPublicKey() string
			}); ok {
				remotePublicKey = vi.GetPublicKey()
			} else {
				// Reflection으로 PublicKey 필드 접근 (간단한 방법)
				// 또는 타입 단언으로 접근
				s.logger.Warn("VASP 정보 타입 변환 실패, 기본값 사용", map[string]interface{}{
					"vaspInfo_type": fmt.Sprintf("%T", vaspInfo),
				})
				remotePublicKey = "8DJomhrvr0zD11+m3nwG3ZeO9OsSY8uLHdA7WgoaX0g=" // Fallback
			}

			if remotePublicKey != "" && remotePublicKey != "8DJomhrvr0zD11+m3nwG3ZeO9OsSY8uLHdA7WgoaX0g=" {
				s.logger.Info("VASP 공개키 조회 성공", map[string]interface{}{
					"to_address":     msigQueue.ToAddress,
					"public_key_len": len(remotePublicKey),
				})
			}
		}
	} else {
		s.logger.Warn("VASP 레지스트리가 설정되지 않음, 기본값 사용", nil)
		remotePublicKey = "8DJomhrvr0zD11+m3nwG3ZeO9OsSY8uLHdA7WgoaX0g=" // Fallback
	}

	s.logger.Debug("CodeVASP ReportTransferResult 호출 준비", map[string]interface{}{
		"transfer_id": msigQueue.TransferID,
		"txid":        txid,
		"vout":        "0",
	})

	_, err = s.codeVaspClient.ReportTransferResult(ctx, msigQueue.TransferID, txid, "0", remotePublicKey)
	if err != nil {
		s.logger.Error("CodeVASP ReportTransferResult 호출 실패", err, map[string]interface{}{
			"transfer_id": msigQueue.TransferID,
			"txid":        txid,
		})
		return fmt.Errorf("CodeVASP ReportTransferResult 호출 실패: %w", err)
	}

	s.logger.Info("CodeVASP ReportTransferResult 호출 성공", map[string]interface{}{
		"transfer_id": msigQueue.TransferID,
		"txid":        txid,
	})

	// 4. withdraw_transaction_records 업데이트
	// tx_uuid로 조회
	withdrawRecord, err := s.withdrawRepo.GetByTxUUID(ctx, task.TxNetwork, task.TxCurrency, task.TxUUID)
	if err != nil {
		s.logger.Error("withdraw_transaction_records 조회 실패", err, map[string]interface{}{
			"task_uuid": task.TxUUID,
			"network":   task.TxNetwork,
			"currency":  task.TxCurrency,
		})
		return fmt.Errorf("withdraw_transaction_records 조회 실패: %w", err)
	}

	// confirmed_at, confirmed_tx_hash 업데이트
	now := time.Now()
	withdrawRecord.ConfirmedAt = &now
	withdrawRecord.ConfirmedTxHash = &txid
	confirmedReason := "블록체인 확정 완료"
	withdrawRecord.ConfirmedTxReason = &confirmedReason

	err = s.withdrawRepo.Update(ctx, task.TxNetwork, task.TxCurrency, withdrawRecord)
	if err != nil {
		s.logger.Error("withdraw_transaction_records 업데이트 실패", err, map[string]interface{}{
			"task_uuid": task.TxUUID,
			"network":   task.TxNetwork,
			"currency":  task.TxCurrency,
		})
		return fmt.Errorf("withdraw_transaction_records 업데이트 실패: %w", err)
	}

	s.logger.Info("출금 완료 처리 완료", map[string]interface{}{
		"task_uuid":   task.TxUUID,
		"transfer_id": msigQueue.TransferID,
		"txid":        txid,
		"network":     task.TxNetwork,
		"currency":    task.TxCurrency,
	})

	return nil
}
