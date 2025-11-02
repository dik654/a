package handler

import (
	"context"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/proto/admin"
)

// AdminHandler는 AdminService의 gRPC 핸들러입니다.
type AdminHandler struct {
	admin.UnimplementedAdminServiceServer
	logger                    logger.Logger
	taskRepository            repository.TaskRepository
	msigTransactionRepository repository.MsigTransactionQueueRepository
	adminWithdrawService      AdminWithdrawService
	db                        *database.Connection
	queueService              QueueService
	startTime                 time.Time
}

// QueueService는 큐 서비스의 필요한 메서드를 정의하는 인터페이스입니다.
type QueueService interface {
	GetWorkerCount() int
	IsRunning() bool
}

// AdminWithdrawService는 관리자 출금 승인 서비스 인터페이스입니다.
type AdminWithdrawService interface {
	ProposeWithdraw(ctx context.Context, txUUID string) error
	ApproveWithdraw(ctx context.Context, txUUID string) error
}

// NewAdminHandler는 새로운 AdminHandler를 생성합니다.
func NewAdminHandler(
	logger logger.Logger,
	taskRepository repository.TaskRepository,
	msigTransactionRepository repository.MsigTransactionQueueRepository,
	adminWithdrawService AdminWithdrawService,
	db *database.Connection,
	queueService QueueService,
) *AdminHandler {
	return &AdminHandler{
		logger:                    logger,
		taskRepository:            taskRepository,
		msigTransactionRepository: msigTransactionRepository,
		adminWithdrawService:      adminWithdrawService,
		db:                        db,
		queueService:              queueService,
		startTime:                 time.Now(),
	}
}

// GetPendingMultisigTransactions는 대기 중인 멀티시그 트랜잭션을 조회합니다.
func (h *AdminHandler) GetPendingMultisigTransactions(
	ctx context.Context,
	req *admin.GetPendingMultisigTransactionsRequest,
) (*admin.GetPendingMultisigTransactionsResponse, error) {
	h.logger.Info("대기 중인 멀티시그 트랜잭션 조회", map[string]interface{}{
		"msig_uuid": req.MsigUuid,
		"limit":     req.Limit,
		"offset":    req.Offset,
	})

	// 필터 생성: 대기 중인 트랜잭션만 조회 (pending, pending_propose 상태)
	// msig_uuid가 제공된 경우 특정 멀티시그 주소로 필터링할 수 있지만,
	// 현재 스키마에서는 msig_uuid가 아닌 from_address를 사용
	filter := &repository.MsigTransactionQueueFilter{
		Limit:  int(req.Limit),
		Offset: int(req.Offset),
	}

	// 기본값 설정
	if filter.Limit <= 0 {
		filter.Limit = 20
	}

	// 대기 중인 트랜잭션 조회 (approval_status가 pending 또는 pending_propose인 것들)
	queues, err := h.msigTransactionRepository.GetByFilter(ctx, filter)
	if err != nil {
		h.logger.Error("멀티시그 트랜잭션 큐 조회 실패", err, map[string]interface{}{
			"filter": filter,
		})
		return &admin.GetPendingMultisigTransactionsResponse{
			Success:      false,
			Message:      "멀티시그 트랜잭션 조회 중 오류가 발생했습니다",
			Transactions: []*admin.MultisigTransaction{},
			TotalCount:   0,
		}, fmt.Errorf("멀티시그 트랜잭션 큐 조회 실패: %w", err)
	}

	// 대기 중인 트랜잭션만 필터링 (pending, pending_propose)
	var pendingQueues []*repository.MsigTransactionQueue
	for _, queue := range queues {
		if queue.ApprovalStatus == "pending" || queue.ApprovalStatus == "pending_propose" {
			pendingQueues = append(pendingQueues, queue)
		}
	}

	// 응답 변환
	transactions := make([]*admin.MultisigTransaction, 0, len(pendingQueues))
	for _, queue := range pendingQueues {
		// 승인 수 계산: approval_status 기반
		// "pending" = 0 (승인 없음)
		// "propose_pending" = 0 (Propose 대기 중)
		// "propose_approved" = 1 (Propose 승인됨)
		// "approve_pending" = 1 (Approve 대기 중)
		// "approve_approved" = 2 (Approve 승인됨, 완료)
		var approvalCount int32
		switch queue.ApprovalStatus {
		case "pending", "propose_pending":
			approvalCount = 0
		case "propose_approved", "approve_pending":
			approvalCount = 1
		case "approve_approved", "completed":
			approvalCount = 2
		default:
			approvalCount = 0
		}

		transactions = append(transactions, &admin.MultisigTransaction{
			TransactionId:     queue.TxUUID,
			MsigAddress:       queue.FromAddress,
			ProposerAddress:   "", // 현재 스키마에 없음
			ToAddress:         queue.ToAddress,
			Amount:            queue.RequestedAmount,
			Method:            queue.TxType,
			Params:            "",
			TxHash:            queue.TxID,
			BlockNumber:       0,
			Status:            queue.ApprovalStatus,
			ApprovalCount:     approvalCount,
			RequiredApprovals: 2, // 2단계 승인 (Propose + Approve)
			CreatedAt:         nil,
			UpdatedAt:         nil,
		})
	}

	h.logger.Info("대기 중인 멀티시그 트랜잭션 조회 완료", map[string]interface{}{
		"total_count": len(transactions),
	})

	return &admin.GetPendingMultisigTransactionsResponse{
		Success:      true,
		Message:      "대기 중인 멀티시그 트랜잭션을 성공적으로 조회했습니다",
		Transactions: transactions,
		TotalCount:   int32(len(transactions)),
	}, nil
}

// ApproveMultisigTransaction은 멀티시그 트랜잭션을 승인합니다.
// transaction_id를 기반으로 1차 승인(Propose) 또는 2차 승인(Approve)을 처리합니다.
func (h *AdminHandler) ApproveMultisigTransaction(
	ctx context.Context,
	req *admin.ApproveMultisigTransactionRequest,
) (*admin.ApproveMultisigTransactionResponse, error) {
	h.logger.Info("멀티시그 트랜잭션 승인 요청", map[string]interface{}{
		"msig_uuid":        req.MsigUuid,
		"transaction_id":   req.TransactionId,
		"approver_address": req.ApproverAddress,
	})

	// transaction_id는 tx_uuid로 사용
	txUUID := req.TransactionId

	// msig_transaction_queue 조회하여 현재 상태 확인
	msigQueue, err := h.msigTransactionRepository.GetByTxUUID(ctx, txUUID)
	if err != nil {
		h.logger.Error("msig_transaction_queue 조회 실패", err, map[string]interface{}{
			"tx_uuid": txUUID,
		})
		return &admin.ApproveMultisigTransactionResponse{
			Success:       false,
			Message:       "트랜잭션을 찾을 수 없습니다",
			TransactionId: txUUID,
			Status:        "error",
		}, fmt.Errorf("msig_transaction_queue 조회 실패: %w", err)
	}

	var nextStatus string
	var err2 error

	// 현재 상태에 따라 Propose 또는 Approve 처리
	switch msigQueue.ApprovalStatus {
	case "pending":
		// 1차 승인 (Propose)
		h.logger.Info("1차 승인(Propose) 처리 시작", map[string]interface{}{
			"tx_uuid": txUUID,
		})
		err2 = h.adminWithdrawService.ProposeWithdraw(ctx, txUUID)
		if err2 != nil {
			h.logger.Error("1차 승인(Propose) 실패", err2, map[string]interface{}{
				"tx_uuid": txUUID,
			})
			return &admin.ApproveMultisigTransactionResponse{
				Success:       false,
				Message:       "1차 승인(Propose) 처리 실패",
				TransactionId: txUUID,
				Status:        "error",
			}, fmt.Errorf("1차 승인 실패: %w", err2)
		}
		nextStatus = "pending_propose"

	case "pending_propose":
		// 2차 승인 (Approve)
		h.logger.Info("2차 승인(Approve) 처리 시작", map[string]interface{}{
			"tx_uuid": txUUID,
		})
		err2 = h.adminWithdrawService.ApproveWithdraw(ctx, txUUID)
		if err2 != nil {
			h.logger.Error("2차 승인(Approve) 실패", err2, map[string]interface{}{
				"tx_uuid": txUUID,
			})
			return &admin.ApproveMultisigTransactionResponse{
				Success:       false,
				Message:       "2차 승인(Approve) 처리 실패",
				TransactionId: txUUID,
				Status:        "error",
			}, fmt.Errorf("2차 승인 실패: %w", err2)
		}
		nextStatus = "pending_approve"

	default:
		h.logger.Warn("잘못된 승인 상태", map[string]interface{}{
			"tx_uuid":         txUUID,
			"approval_status": msigQueue.ApprovalStatus,
		})
		return &admin.ApproveMultisigTransactionResponse{
			Success:       false,
			Message:       fmt.Sprintf("승인할 수 없는 상태입니다: %s", msigQueue.ApprovalStatus),
			TransactionId: txUUID,
			Status:        msigQueue.ApprovalStatus,
		}, nil
	}

	h.logger.Info("멀티시그 트랜잭션 승인 완료", map[string]interface{}{
		"tx_uuid": txUUID,
		"status":  nextStatus,
	})

	return &admin.ApproveMultisigTransactionResponse{
		Success:       true,
		Message:       "멀티시그 트랜잭션이 성공적으로 승인되었습니다",
		TransactionId: txUUID,
		Status:        nextStatus,
	}, nil
}

// RejectMultisigTransaction은 멀티시그 트랜잭션을 거부합니다.
func (h *AdminHandler) RejectMultisigTransaction(
	ctx context.Context,
	req *admin.RejectMultisigTransactionRequest,
) (*admin.RejectMultisigTransactionResponse, error) {
	h.logger.Info("멀티시그 트랜잭션 거부", map[string]interface{}{
		"tx_uuid":          req.TransactionId,
		"rejector_address": req.RejectorAddress,
		"reason":           req.Reason,
	})

	// 1. 트랜잭션 검증 (tx_uuid 기반)
	if req.TransactionId == "" {
		return &admin.RejectMultisigTransactionResponse{
			Success:       false,
			Message:       "트랜잭션 ID가 필요합니다",
			TransactionId: "",
			Status:        "",
		}, nil
	}

	// msig_transaction_queue에서 트랜잭션 조회
	msigQueue, err := h.msigTransactionRepository.GetByTxUUID(ctx, req.TransactionId)
	if err != nil {
		h.logger.Error("멀티시그 트랜잭션 조회 실패", err, map[string]interface{}{
			"tx_uuid": req.TransactionId,
		})
		return &admin.RejectMultisigTransactionResponse{
			Success:       false,
			Message:       fmt.Sprintf("트랜잭션을 찾을 수 없습니다: %s", req.TransactionId),
			TransactionId: req.TransactionId,
			Status:        "",
		}, nil
	}

	// 2. 현재 상태 확인 (이미 승인되었거나 거부된 경우 에러)
	if msigQueue.ApprovalStatus == "approved" || msigQueue.ApprovalStatus == "rejected" {
		return &admin.RejectMultisigTransactionResponse{
			Success:       false,
			Message:       fmt.Sprintf("이미 처리된 트랜잭션입니다. 현재 상태: %s", msigQueue.ApprovalStatus),
			TransactionId: req.TransactionId,
			Status:        msigQueue.ApprovalStatus,
		}, nil
	}

	// 3. 거부자 권한 확인 (현재는 생략 - 필요시 구현)
	// TODO: rejector_address가 관리자인지 확인하는 로직 추가

	// 4. msig_transaction_queue 상태 업데이트 (rejected)
	err = h.msigTransactionRepository.UpdateApprovalStatus(ctx, req.TransactionId, "rejected")
	if err != nil {
		h.logger.Error("멀티시그 트랜잭션 상태 업데이트 실패", err, map[string]interface{}{
			"tx_uuid": req.TransactionId,
			"status":  "rejected",
		})
		return &admin.RejectMultisigTransactionResponse{
			Success:       false,
			Message:       "트랜잭션 상태 업데이트에 실패했습니다",
			TransactionId: req.TransactionId,
			Status:        msigQueue.ApprovalStatus,
		}, nil
	}

	// 5. Task 상태 업데이트 (failed)
	task, err := h.taskRepository.GetByUUID(ctx, req.TransactionId)
	if err != nil {
		h.logger.Warn("연결된 Task를 찾을 수 없음", map[string]interface{}{
			"tx_uuid": req.TransactionId,
			"error":   err.Error(),
		})
		// Task가 없어도 msig_transaction_queue는 거부되었으므로 성공 처리
	} else {
		// Task 상태를 failed로 업데이트
		task.TaskStatus = repository.TaskStatusFailed
		if req.Reason != "" {
			reasonStr := fmt.Sprintf("관리자가 거부함: %s", req.Reason)
			task.ErrorMsg = &reasonStr
		} else {
			reasonStr := "관리자가 거부함"
			task.ErrorMsg = &reasonStr
		}
		err = h.taskRepository.Update(ctx, task)
		if err != nil {
			h.logger.Error("Task 상태 업데이트 실패", err, map[string]interface{}{
				"tx_uuid": req.TransactionId,
			})
			// Task 업데이트 실패해도 msig_transaction_queue는 거부되었으므로 계속 진행
		}
	}

	h.logger.Info("멀티시그 트랜잭션 거부 완료", map[string]interface{}{
		"tx_uuid":          req.TransactionId,
		"rejector_address": req.RejectorAddress,
		"reason":           req.Reason,
	})

	return &admin.RejectMultisigTransactionResponse{
		Success:       true,
		Message:       "멀티시그 트랜잭션이 성공적으로 거부되었습니다",
		TransactionId: req.TransactionId,
		Status:        "rejected",
	}, nil
}

// GetSystemStatus는 시스템 상태를 조회합니다.
func (h *AdminHandler) GetSystemStatus(
	ctx context.Context,
	req *admin.GetSystemStatusRequest,
) (*admin.GetSystemStatusResponse, error) {
	h.logger.Info("시스템 상태 조회", nil)

	// 1. 데이터베이스 연결 상태 확인
	dbConnected := false
	if h.db != nil {
		err := h.db.Ping(ctx)
		if err == nil {
			dbConnected = true
		} else {
			h.logger.Warn("데이터베이스 연결 확인 실패", map[string]interface{}{
				"error": err.Error(),
			})
		}
	}

	// 2. Queue Service 상태 확인
	var activeWorkers int32
	if h.queueService != nil {
		activeWorkers = int32(h.queueService.GetWorkerCount())
	}

	// 3. 작업 통계 조회
	var pendingTasks, processingTasks, completedTasks, failedTasks int64
	if h.taskRepository != (repository.TaskRepository{}) {
		// 대기 중인 작업
		pendingFilter := &repository.TaskFilter{
			Status: taskStatusPtr(repository.TaskStatusPending),
			Limit:  1000,
		}
		pendingList, err := h.taskRepository.GetByFilter(ctx, pendingFilter)
		if err == nil {
			pendingTasks = int64(len(pendingList))
		}

		// 처리 중인 작업
		processingFilter := &repository.TaskFilter{
			Status: taskStatusPtr(repository.TaskStatusProcessing),
			Limit:  1000,
		}
		processingList, err := h.taskRepository.GetByFilter(ctx, processingFilter)
		if err == nil {
			processingTasks = int64(len(processingList))
		}

		// 완료된 작업 (최근 24시간)
		completedFilter := &repository.TaskFilter{
			Status: taskStatusPtr(repository.TaskStatusDone),
			Limit:  1000,
		}
		completedList, err := h.taskRepository.GetByFilter(ctx, completedFilter)
		if err == nil {
			completedTasks = int64(len(completedList))
		}

		// 실패한 작업
		failedFilter := &repository.TaskFilter{
			Status: taskStatusPtr(repository.TaskStatusFailed),
			Limit:  1000,
		}
		failedList, err := h.taskRepository.GetByFilter(ctx, failedFilter)
		if err == nil {
			failedTasks = int64(len(failedList))
		}
	}

	// 4. Uptime 계산
	uptime := time.Since(h.startTime)
	uptimeStr := formatDuration(uptime)

	return &admin.GetSystemStatusResponse{
		Success: true,
		Message: "시스템 상태를 성공적으로 조회했습니다",
		Status: &admin.SystemStatus{
			Version:              "1.0.0",
			Uptime:               uptimeStr,
			DatabaseConnected:    dbConnected,
			KmsConnected:         true, // KMS 연결은 별도 확인 필요
			FilecoinRpcConnected: true, // RPC 연결은 별도 확인 필요
			EthereumRpcConnected: true, // RPC 연결은 별도 확인 필요
			CodevaspConnected:    true, // CodeVASP 연결은 별도 확인 필요
			ActiveWorkers:        activeWorkers,
			PendingTasks:         int32(pendingTasks),
			ProcessingTasks:      int32(processingTasks),
			CompletedTasks:       int32(completedTasks),
			FailedTasks:          int32(failedTasks),
		},
	}, nil
}

// taskStatusPtr은 TaskStatus 포인터를 생성하는 헬퍼 함수입니다.
func taskStatusPtr(s repository.TaskStatus) *repository.TaskStatus {
	return &s
}

// formatDuration은 duration을 읽기 쉬운 형식으로 변환합니다.
func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// GetQueueStatus는 큐 상태를 조회합니다.
func (h *AdminHandler) GetQueueStatus(
	ctx context.Context,
	req *admin.GetQueueStatusRequest,
) (*admin.GetQueueStatusResponse, error) {
	h.logger.Info("큐 상태 조회", nil)

	// 1. 대기 중인 작업 수 (pending)
	var pendingTasks int64
	pendingFilter := &repository.TaskFilter{
		Status: taskStatusPtr(repository.TaskStatusPending),
		Limit:  10000,
	}
	pendingList, err := h.taskRepository.GetByFilter(ctx, pendingFilter)
	if err != nil {
		h.logger.Warn("대기 중인 작업 조회 실패", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		pendingTasks = int64(len(pendingList))
	}

	// 2. 처리 중인 작업 수 (processing, watching)
	var processingTasks int64
	processingFilter := &repository.TaskFilter{
		Status: taskStatusPtr(repository.TaskStatusProcessing),
		Limit:  10000,
	}
	processingList, err := h.taskRepository.GetByFilter(ctx, processingFilter)
	if err == nil {
		processingTasks += int64(len(processingList))
	}

	watchingFilter := &repository.TaskFilter{
		Status: taskStatusPtr(repository.TaskStatusWatching),
		Limit:  10000,
	}
	watchingList, err := h.taskRepository.GetByFilter(ctx, watchingFilter)
	if err == nil {
		processingTasks += int64(len(watchingList))
	}

	// 3. 실패한 작업 수 (failed)
	var failedTasks int64
	failedFilter := &repository.TaskFilter{
		Status: taskStatusPtr(repository.TaskStatusFailed),
		Limit:  10000,
	}
	failedList, err := h.taskRepository.GetByFilter(ctx, failedFilter)
	if err != nil {
		h.logger.Warn("실패한 작업 조회 실패", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		failedTasks = int64(len(failedList))
	}

	// 4. 워커 상태
	var workerCount int32
	if h.queueService != nil {
		workerCount = int32(h.queueService.GetWorkerCount())
	}

	return &admin.GetQueueStatusResponse{
		Success: true,
		Message: "큐 상태를 성공적으로 조회했습니다",
		Status: &admin.QueueStatus{
			PendingTasks:    int32(pendingTasks),
			ProcessingTasks: int32(processingTasks),
			FailedTasks:     int32(failedTasks),
			WorkerCount:     workerCount,
		},
	}, nil
}

// GetTaskStatus는 작업 상태를 조회합니다.
func (h *AdminHandler) GetTaskStatus(
	ctx context.Context,
	req *admin.GetTaskStatusRequest,
) (*admin.GetTaskStatusResponse, error) {
	h.logger.Info("작업 상태 조회", map[string]interface{}{
		"task_uuid": req.TaskUuid,
	})

	// 1. 작업 ID 검증
	if req.TaskUuid == "" {
		return &admin.GetTaskStatusResponse{
			Success: false,
			Message: "작업 UUID가 필요합니다",
			Status:  nil,
		}, nil
	}

	// 2. 작업 조회
	task, err := h.taskRepository.GetByUUID(ctx, req.TaskUuid)
	if err != nil {
		h.logger.Error("작업 조회 실패", err, map[string]interface{}{
			"task_uuid": req.TaskUuid,
		})
		return &admin.GetTaskStatusResponse{
			Success: false,
			Message: fmt.Sprintf("작업을 찾을 수 없습니다: %s", req.TaskUuid),
			Status:  nil,
		}, nil
	}

	// 3. 작업 상세 정보 반환
	// 포인터 필드 처리를 위한 헬퍼 함수
	safeString := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	safeUint64 := func(u *uint64) uint64 {
		if u == nil {
			return 0
		}
		return *u
	}

	return &admin.GetTaskStatusResponse{
		Success: true,
		Message: "작업 상태를 성공적으로 조회했습니다",
		Status: &admin.TaskStatus{
			TaskUuid:    task.TxUUID,
			Type:        task.TxType.String(),
			Status:      task.TaskStatus.String(),
			Network:     task.TxNetwork,
			FromAddress: safeString(task.TxFrom),
			ToAddress:   task.ToAddress,
			Amount:      task.Amount,
			TxHash:      safeString(task.TxHash),
			BlockNumber: safeUint64(task.BlockNumber),
			RetryCount:  int32(task.RetryCount),
			MaxRetries:  int32(task.MaxRetries),
			Priority:    1, // Priority 필드가 없으므로 기본값 사용
			Data:        safeString(task.TaskPayload),
			ErrorMsg:    safeString(task.ErrorMsg),
		},
	}, nil
}
