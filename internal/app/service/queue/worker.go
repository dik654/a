package queue

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/infrastructure/tracing"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/internal/app/service/interfaces"
)

// Worker는 작업을 처리하는 워커입니다.
type Worker struct {
	id             int
	addressGate    *AddressGate
	router         interfaces.Router
	taskRepo       *repository.TaskRepository
	logger         logger.Logger
	tracer         *tracing.SimpleTracer
	stopCh         chan struct{}
	wg             sync.WaitGroup
	running        bool
	mu             sync.RWMutex
	tasksProcessed int
	tasksFailed    int
}

// NewWorker는 새로운 Worker를 생성합니다.
func NewWorker(
	id int,
	addressGate *AddressGate,
	router interfaces.Router,
	taskRepo *repository.TaskRepository,
	logger logger.Logger,
) (*Worker, error) {
	if addressGate == nil {
		return nil, fmt.Errorf("AddressGate가 nil입니다")
	}
	if router == nil {
		return nil, fmt.Errorf("Router가 nil입니다")
	}
	if taskRepo == nil {
		return nil, fmt.Errorf("TaskRepository가 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	// 추적기 생성
	tracer := tracing.NewSimpleTracer(logger)

	return &Worker{
		id:          id,
		addressGate: addressGate,
		router:      router,
		taskRepo:    taskRepo,
		logger:      logger,
		tracer:      tracer,
		stopCh:      make(chan struct{}),
	}, nil
}

// Start는 워커를 시작합니다.
func (w *Worker) Start(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.running {
		return fmt.Errorf("워커가 이미 실행 중입니다: %d", w.id)
	}

	w.running = true
	w.stopCh = make(chan struct{})

	w.logger.Info("워커 시작", map[string]interface{}{
		"worker_id": w.id,
	})

	w.wg.Add(1)
	go w.run(ctx)

	return nil
}

// Stop은 워커를 중지합니다.
func (w *Worker) Stop() error {
	w.mu.Lock()
	if !w.running {
		w.mu.Unlock()
		return fmt.Errorf("워커가 실행 중이 아닙니다: %d", w.id)
	}

	w.logger.Info("워커 중지 요청", map[string]interface{}{
		"worker_id": w.id,
	})

	w.running = false
	close(w.stopCh)
	w.mu.Unlock()

	// Timeout을 사용하여 워커 종료 대기
	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		w.logger.Info("워커 중지 완료", map[string]interface{}{
			"worker_id": w.id,
		})
		return nil
	case <-time.After(10 * time.Second):
		w.logger.Warn("워커 중지 타임아웃", map[string]interface{}{
			"worker_id": w.id,
		})
		return fmt.Errorf("워커 중지 타임아웃: %d", w.id)
	}
}

// GetID는 워커 ID를 반환합니다.
func (w *Worker) GetID() int {
	return w.id
}

// IsRunning은 워커가 실행 중인지 확인합니다.
func (w *Worker) IsRunning() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.running
}

// GetTasksProcessed는 처리된 작업 수를 반환합니다.
func (w *Worker) GetTasksProcessed() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.tasksProcessed
}

// GetTasksFailed는 실패한 작업 수를 반환합니다.
func (w *Worker) GetTasksFailed() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.tasksFailed
}

// run은 워커의 메인 루프입니다.
func (w *Worker) run(ctx context.Context) {
	defer w.wg.Done()

	w.logger.Info("워커 메인 루프 시작", map[string]interface{}{
		"worker_id": w.id,
	})

	for {
		select {
		case <-w.stopCh:
			w.logger.Info("워커 중지 신호 수신", map[string]interface{}{
				"worker_id": w.id,
			})
			return
		case <-ctx.Done():
			w.logger.Info("컨텍스트 취소됨", map[string]interface{}{
				"worker_id": w.id,
			})
			return
		default:
			// 작업 처리
			if err := w.processNextTask(ctx); err != nil {
				w.logger.Error("작업 처리 실패", err, map[string]interface{}{
					"worker_id": w.id,
				})
				// 잠시 대기 후 재시도
				time.Sleep(1 * time.Second)
			}
		}
	}
}

// processNextTask는 다음 작업을 처리합니다.
func (w *Worker) processNextTask(ctx context.Context) error {
	// 원자적으로 대기 중인 작업 하나를 조회하고 Processing 상태로 변경
	task, err := w.taskRepo.GetAndLockPendingTask(ctx)
	if err != nil {
		return fmt.Errorf("대기 중인 작업 조회 실패: %w", err)
	}

	if task == nil {
		// Pending 작업이 없으면 Processing 상태로 오래 남아있는 작업을 원자적으로 복구
		task, err = w.taskRepo.GetAndLockStuckProcessingTask(ctx, 5)
		if err != nil {
			w.logger.Error("처리 중인 작업 조회 실패", err, map[string]interface{}{
				"worker_id": w.id,
			})
			time.Sleep(100 * time.Millisecond)
			return nil
		}

		if task == nil {
			// 처리할 작업이 없으면 잠시 대기
			time.Sleep(100 * time.Millisecond)
			return nil
		}

		// 복구된 작업의 현재 상태 재확인 (done/failed/watching 상태면 처리하지 않음)
		currentTask, err := w.taskRepo.GetByID(ctx, task.ID)
		if err != nil {
			w.logger.Warn("복구된 작업 상태 조회 실패, 안전을 위해 처리 건너뛰기", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"error":     err.Error(),
			})
			return nil
		}

		if currentTask != nil {
			if currentTask.TaskStatus == repository.TaskStatusDone {
				w.logger.Warn("복구된 작업이 이미 완료됨, 처리 건너뛰기", map[string]interface{}{
					"worker_id": w.id,
					"task_id":   task.ID,
					"task_uuid": task.UUID,
					"status":    currentTask.TaskStatus.String(),
				})
				return nil
			}
			if currentTask.TaskStatus == repository.TaskStatusFailed {
				w.logger.Warn("복구된 작업이 이미 실패함, 처리 건너뛰기", map[string]interface{}{
					"worker_id": w.id,
					"task_id":   task.ID,
					"task_uuid": task.UUID,
					"status":    currentTask.TaskStatus.String(),
				})
				return nil
			}
			if currentTask.TaskStatus == repository.TaskStatusWatching {
				// Watching 상태는 Finalizer가 처리해야 하므로 Worker가 처리하지 않음
				w.logger.Warn("복구된 작업이 Watching 상태임 (Finalizer가 처리해야 함), 처리 건너뛰기", map[string]interface{}{
					"worker_id": w.id,
					"task_id":   task.ID,
					"task_uuid": task.UUID,
					"status":    currentTask.TaskStatus.String(),
				})
				return nil
			}
			if currentTask.TaskStatus == repository.TaskStatusProcessing {
				// Processing 상태가 아직 유지되고 있으면 다른 worker가 처리 중일 수 있음
				w.logger.Warn("복구된 작업이 여전히 Processing 상태임 (다른 worker가 처리 중일 수 있음), 처리 건너뛰기", map[string]interface{}{
					"worker_id": w.id,
					"task_id":   task.ID,
					"task_uuid": task.UUID,
					"status":    currentTask.TaskStatus.String(),
				})
				return nil
			}
			// 현재 상태로 task 업데이트
			task.TaskStatus = currentTask.TaskStatus
		}

		w.logger.Warn("처리 중 상태로 오래 남아있는 작업 복구 완료 (Pending으로 리셋, started_at=NULL은 정상)", map[string]interface{}{
			"worker_id":           w.id,
			"task_id":             task.ID,
			"task_uuid":           task.TxUUID,
			"reset_started_at":    task.StartedAt,        // Pending으로 리셋되었으므로 NULL
			"original_started_at": currentTask.StartedAt, // 복구 전 원래 값
			"tx_hash":             task.TxHash,
			"task_status":         task.TaskStatus.String(),
		})
		// task는 이미 Pending 상태로 리셋되었으므로 바로 처리
	}

	// task가 이미 Processing 상태로 변경되었으므로 바로 처리
	return w.processTask(ctx, task)
}

// processTask는 개별 작업을 처리합니다.
func (w *Worker) processTask(ctx context.Context, task *repository.Task) error {
	// 작업 상태 확인: 이미 완료되었거나 실패한 작업은 처리하지 않음
	currentTask, err := w.taskRepo.GetByID(ctx, task.ID)
	if err != nil {
		w.logger.Warn("작업 현재 상태 조회 실패, 계속 진행", map[string]interface{}{
			"worker_id": w.id,
			"task_id":   task.ID,
			"error":     err.Error(),
		})
	} else if currentTask != nil {
		// 이미 완료되었거나 실패한 작업은 처리하지 않음
		if currentTask.TaskStatus == repository.TaskStatusDone {
			w.logger.Warn("작업이 이미 완료됨, 처리 건너뛰기", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
				"status":    currentTask.TaskStatus.String(),
			})
			return nil
		}
		if currentTask.TaskStatus == repository.TaskStatusFailed {
			w.logger.Warn("작업이 이미 실패함, 처리 건너뛰기", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
				"status":    currentTask.TaskStatus.String(),
			})
			return nil
		}
		// 현재 상태로 task 업데이트
		task.TaskStatus = currentTask.TaskStatus
	}

	// 워크플로우 추적 시작
	traceID := tracing.GenerateTraceID()
	startTime := time.Now()

	w.tracer.LogWorkflowStep(ctx, string(traceID), "user_request", "worker", "작업 처리 시작", map[string]interface{}{
		"worker_id": w.id,
		"task_id":   task.ID,
		"task_uuid": task.UUID,
		"network":   task.Network,
		"type":      task.Type.String(),
	})

	// 1. 주소 게이트 락 획득
	taskInfo := fmt.Sprintf("%d:%d", task.ID, w.id)

	w.logger.Info("AddressGate 락 획득 시도", map[string]interface{}{
		"worker_id":    w.id,
		"task_id":      task.ID,
		"task_uuid":    task.UUID,
		"network":      task.Network,
		"from_address": task.FromAddress,
		"task_info":    taskInfo,
		"timestamp":    time.Now(),
	})

	if err := w.addressGate.Acquire(ctx, task.Network, task.FromAddress, taskInfo); err != nil {
		return fmt.Errorf("주소 게이트 락 획득 실패: %w", err)
	}

	w.logger.Info("AddressGate 락 획득 완료 (워커 레벨)", map[string]interface{}{
		"worker_id":    w.id,
		"task_id":      task.ID,
		"task_uuid":    task.UUID,
		"network":      task.Network,
		"from_address": task.FromAddress,
		"task_info":    taskInfo,
		"timestamp":    time.Now(),
	})

	// 시뮬레이션 모드에서 인위적 지연 추가 (시각적 확인용)
	simulationMode := os.Getenv("SIMULATION_MODE") == "true"
	simulationDelaySec := getSimulationDelaySeconds()
	if simulationMode && simulationDelaySec > 0 {
		w.logger.Info("시뮬레이션 모드: 인위적 지연 추가 (락 보유 중)", map[string]interface{}{
			"worker_id":     w.id,
			"task_id":       task.ID,
			"delay_seconds": simulationDelaySec,
			"network":       task.Network,
			"from_address":  task.FromAddress,
		})
		time.Sleep(time.Duration(simulationDelaySec) * time.Second)
	}

	// 락 해제 보장
	defer func() {
		w.logger.Info("AddressGate 락 해제 시도", map[string]interface{}{
			"worker_id":    w.id,
			"task_id":      task.ID,
			"task_uuid":    task.UUID,
			"network":      task.Network,
			"from_address": task.FromAddress,
			"task_info":    taskInfo,
			"timestamp":    time.Now(),
		})

		if err := w.addressGate.Release(ctx, task.Network, task.FromAddress, taskInfo); err != nil {
			w.logger.Error("주소 게이트 락 해제 실패", err, map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
			})
		} else {
			w.logger.Info("AddressGate 락 해제 완료 (워커 레벨)", map[string]interface{}{
				"worker_id":    w.id,
				"task_id":      task.ID,
				"task_uuid":    task.UUID,
				"network":      task.Network,
				"from_address": task.FromAddress,
				"task_info":    taskInfo,
				"timestamp":    time.Now(),
			})
		}
	}()

	// 2. 작업 상태는 이미 GetAndLockPendingTask에서 Processing으로 변경됨
	// started_at과 updated_at도 이미 설정됨

	// 3. 라우터를 통해 적절한 컴포넌트 선택
	command := w.getCommandFromTaskType(task.Type)
	preflight, executor, _, err := w.router.Route(task.Network, command)
	if err != nil {
		return fmt.Errorf("라우팅 실패: %w", err)
	}

	// 4. Preflight 검증
	w.tracer.LogWorkflowStep(ctx, string(traceID), "preflight", "preflight", "Preflight 검증 시작", map[string]interface{}{
		"worker_id": w.id,
		"task_id":   task.ID,
	})

	if err := preflight.ValidateTransaction(ctx, task); err != nil {
		w.tracer.LogWorkflowError(ctx, string(traceID), "preflight", "preflight", err, "Preflight 검증 실패", map[string]interface{}{
			"worker_id": w.id,
			"task_id":   task.ID,
		})
		return w.handleTaskFailure(ctx, task, err)
	}

	w.tracer.LogWorkflowStep(ctx, string(traceID), "preflight", "preflight", "Preflight 검증 완료", map[string]interface{}{
		"worker_id": w.id,
		"task_id":   task.ID,
	})

	// 5. Executor 실행
	w.tracer.LogWorkflowStep(ctx, string(traceID), "executor", "executor", "Executor 실행 시작", map[string]interface{}{
		"worker_id": w.id,
		"task_id":   task.ID,
	})

	executionResult, err := executor.ExecuteTransaction(ctx, task)
	if err != nil {
		// Executor 실행 실패 시 tx_hash가 이미 저장되었는지 확인
		// Executor는 트랜잭션 전송 직후 tx_hash를 저장하므로,
		// 에러가 발생했더라도 tx_hash가 있으면 이미 온체인에 전송된 것
		currentTask, getErr := w.taskRepo.GetByID(ctx, task.ID)
		if getErr == nil && currentTask != nil && currentTask.TxHash != nil && *currentTask.TxHash != "" {
			w.logger.Warn("Executor 실행 실패했으나 tx_hash가 이미 저장됨 (트랜잭션은 전송되었을 수 있음)", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"tx_hash":   *currentTask.TxHash,
				"error":     err.Error(),
			})
			// tx_hash가 있으면 Watching 상태로 전환하여 추후 Finalizer가 처리하도록
			// 현재 task 상태를 최신으로 동기화 (started_at 등 중요한 필드 보존)
			task.TxHash = currentTask.TxHash
			task.StartedAt = currentTask.StartedAt                 // started_at 보존
			task.BlockNumber = currentTask.BlockNumber             // block_number 보존
			task.ConfirmationBlock = currentTask.ConfirmationBlock // confirmation_block 보존
			task.TaskStatus = repository.TaskStatusWatching
			task.UpdatedAt = time.Now()

			// 상태 역행 방지를 위해 UpdateIfNotDoneOrFailed 사용
			updated, updateErr := w.taskRepo.UpdateIfNotDoneOrFailed(ctx, task)
			if updateErr != nil {
				w.logger.Error("부분 실패 상태 업데이트 실패", updateErr, map[string]interface{}{
					"worker_id": w.id,
					"task_id":   task.ID,
				})
			} else if !updated {
				w.logger.Warn("작업이 이미 완료되었거나 실패하여 Watching 상태로 업데이트되지 않음", map[string]interface{}{
					"worker_id": w.id,
					"task_id":   task.ID,
				})
			}
			return nil // 이미 tx_hash가 저장되었으므로 실패로 처리하지 않음
		}

		w.logger.Error("Executor 실행 실패", err, map[string]interface{}{
			"worker_id": w.id,
			"task_id":   task.ID,
		})
		return w.handleTaskFailure(ctx, task, err)
	}

	// 6. 실행 결과 업데이트 전 상태 재확인 (done 또는 failed 상태로 변경되었을 수 있음)
	// Executor 실행 중에 Finalizer가 이미 완료 처리했을 수 있으므로 재확인 필요
	currentTask, getErr := w.taskRepo.GetByID(ctx, task.ID)
	if getErr == nil && currentTask != nil {
		if currentTask.TaskStatus == repository.TaskStatusDone {
			w.logger.Warn("작업이 이미 완료됨 (Executor 실행 중 Finalizer가 처리), 실행 결과 업데이트 건너뛰기", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
				"status":    currentTask.TaskStatus.String(),
				"tx_hash":   currentTask.TxHash,
			})
			return nil
		}
		if currentTask.TaskStatus == repository.TaskStatusFailed {
			w.logger.Warn("작업이 이미 실패함, 실행 결과 업데이트 건너뛰기", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
				"status":    currentTask.TaskStatus.String(),
			})
			return nil
		}
		// 현재 상태로 task 업데이트 (다른 필드 변경사항 반영)
		task.TaskStatus = currentTask.TaskStatus
	}

	// 7. 실행 결과 업데이트 (Watching 상태로 변경)
	// 원자적 보호: done 또는 failed 상태가 아닐 때만 업데이트 (데이터베이스 레벨 보호)
	task.TxHash = &executionResult.TxHash
	task.BlockNumber = &executionResult.BlockNumber
	confirmBlockInt64 := int64(executionResult.ConfirmBlock)
	task.ConfirmationBlock = &confirmBlockInt64
	task.TaskStatus = repository.TaskStatusWatching
	task.UpdatedAt = time.Now()

	updated, err := w.taskRepo.UpdateIfNotDoneOrFailed(ctx, task)
	if err != nil {
		return fmt.Errorf("실행 결과 업데이트 실패: %w", err)
	}
	if !updated {
		// 작업이 이미 done 또는 failed 상태였음 (Finalizer가 먼저 처리함)
		// 데이터베이스 WHERE 절에 의해 업데이트가 차단됨
		w.logger.Warn("작업이 이미 완료되었거나 실패하여 watching 상태로 업데이트되지 않음 (원자적 보호)", map[string]interface{}{
			"worker_id": w.id,
			"task_id":   task.ID,
			"task_uuid": task.UUID,
			"tx_hash":   executionResult.TxHash,
		})
		return nil
	}

	// 작업 처리 성공 카운터 증가
	w.mu.Lock()
	w.tasksProcessed++
	w.mu.Unlock()

	w.logger.Info("작업 실행 완료, 확정 블록 대기 중", map[string]interface{}{
		"worker_id":     w.id,
		"task_id":       task.ID,
		"task_uuid":     task.UUID,
		"tx_hash":       executionResult.TxHash,
		"block_number":  executionResult.BlockNumber,
		"confirm_block": executionResult.ConfirmBlock,
	})

	// 워크플로우 추적 완료
	duration := time.Since(startTime)
	w.tracer.LogWorkflowSummary(ctx, string(traceID), task.ID, true, duration, map[string]interface{}{
		"worker_id":     w.id,
		"task_uuid":     task.UUID,
		"tx_hash":       executionResult.TxHash,
		"block_number":  executionResult.BlockNumber,
		"confirm_block": executionResult.ConfirmBlock,
		"network":       task.Network,
		"type":          task.Type.String(),
	})

	return nil
}

// handleTaskFailure는 작업 실패를 처리합니다.
func (w *Worker) handleTaskFailure(ctx context.Context, task *repository.Task, err error) error {
	errorMsg := err.Error()
	task.ErrorMsg = &errorMsg
	task.UpdatedAt = time.Now()

	// 현재 작업 상태 재확인 (done/failed/watching 상태면 업데이트하지 않음)
	currentTask, getErr := w.taskRepo.GetByID(ctx, task.ID)
	if getErr == nil && currentTask != nil {
		if currentTask.TaskStatus == repository.TaskStatusDone {
			w.logger.Warn("작업이 이미 완료됨, 실패 처리 건너뛰기", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
				"status":    currentTask.TaskStatus.String(),
			})
			return err
		}
		if currentTask.TaskStatus == repository.TaskStatusFailed {
			w.logger.Warn("작업이 이미 실패함, 중복 실패 처리 건너뛰기", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
				"status":    currentTask.TaskStatus.String(),
			})
			return err
		}
		if currentTask.TaskStatus == repository.TaskStatusWatching {
			w.logger.Warn("작업이 Watching 상태임, 실패 처리 건너뛰기 (Finalizer가 처리해야 함)", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
				"status":    currentTask.TaskStatus.String(),
			})
			return err
		}
	}

	// 최대 재시도 횟수 확인 (증가 전에 확인)
	if task.RetryCount >= task.MaxRetries {
		task.TaskStatus = repository.TaskStatusFailed

		// 작업 실패 카운터 증가
		w.mu.Lock()
		w.tasksFailed++
		w.mu.Unlock()

		w.logger.Error("작업 최종 실패", err, map[string]interface{}{
			"worker_id":   w.id,
			"task_id":     task.ID,
			"retry_count": task.RetryCount,
			"max_retries": task.MaxRetries,
		})
	} else {
		task.RetryCount++
		// 재시도 대기 시간 계산 (지수 백오프: 2^retry_count 초)
		retryDelaySeconds := int64(1 << (task.RetryCount - 1)) // 1, 2, 4, 8, 16... 초
		if retryDelaySeconds > 300 {                           // 최대 5분
			retryDelaySeconds = 300
		}

		// 재시도 예정 시간 설정
		retryAt := time.Now().Add(time.Duration(retryDelaySeconds) * time.Second)
		task.TaskStatus = repository.TaskStatusPending
		task.UpdatedAt = time.Now()

		w.logger.Warn("작업 재시도 예정", map[string]interface{}{
			"worker_id":       w.id,
			"task_id":         task.ID,
			"retry_count":     task.RetryCount,
			"max_retries":     task.MaxRetries,
			"retry_delay_sec": retryDelaySeconds,
			"retry_at":        retryAt.Format(time.RFC3339),
		})
	}

	// 상태 역행 방지를 위해 UpdateIfNotDoneOrFailed 사용
	if task.TaskStatus == repository.TaskStatusFailed {
		// Failed 상태는 일반 Update 사용
		if updateErr := w.taskRepo.Update(ctx, task); updateErr != nil {
			return fmt.Errorf("작업 실패 업데이트 실패: %w", updateErr)
		}
	} else {
		// Pending 상태로 재시도는 UpdateIfNotDoneOrFailed 사용
		updated, updateErr := w.taskRepo.UpdateIfNotDoneOrFailed(ctx, task)
		if updateErr != nil {
			return fmt.Errorf("작업 재시도 업데이트 실패: %w", updateErr)
		}
		if !updated {
			w.logger.Warn("작업이 이미 완료되었거나 실패하여 재시도 업데이트되지 않음", map[string]interface{}{
				"worker_id": w.id,
				"task_id":   task.ID,
				"task_uuid": task.UUID,
			})
		}
	}

	return err
}

// getSimulationDelaySeconds는 시뮬레이션 모드에서 인위적 지연 시간(초)을 반환합니다.
// SIMULATION_DELAY_SEC 환경변수로 설정 가능하며, 기본값은 0 (지연 없음)입니다.
func getSimulationDelaySeconds() int {
	delayStr := os.Getenv("SIMULATION_DELAY_SEC")
	if delayStr == "" {
		return 0
	}

	delay, err := strconv.Atoi(delayStr)
	if err != nil {
		return 0
	}

	if delay < 0 {
		return 0
	}

	return delay
}

// getCommandFromTaskType은 작업 타입으로부터 명령어를 추출합니다.
func (w *Worker) getCommandFromTaskType(taskType repository.TaskType) string {
	switch taskType {
	case repository.TaskTypeUserPoolDeposit:
		return "deposit"
	case repository.TaskTypeUserPoolWithdraw:
		return "withdraw"
	case repository.TaskTypeLpApprove:
		return "approve"
	case repository.TaskTypeLpDeposit:
		return "deposit"
	case repository.TaskTypeLpWithdraw:
		return "withdraw"
	case repository.TaskTypeMultisigApprove:
		return "multisig_approve"
	default:
		return "transfer"
	}
}
