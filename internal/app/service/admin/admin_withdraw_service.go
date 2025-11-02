package admin

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// AdminWithdrawService는 관리자 출금 승인 서비스입니다.
type AdminWithdrawService struct {
	db                      *database.Connection
	logger                  logger.Logger
	msigQueueRepo           *repository.MsigTransactionQueueRepository
	transactionRecordRepo   repository.TransactionRecordRepository
	taskRepo                *repository.TaskRepository
	companyFeeRepo          *repository.CompanyFeeRepository
	supportedAssetsRepo     *repository.SupportedAssetsRepository
	companyMsigRepo         *repository.CompanyMsigRepository
	multisigProposerService MultisigProposerService
	multisigApproverService MultisigApproverService
}

// MultisigProposerService는 멀티시그 Propose 트랜잭션 생성 인터페이스입니다.
type MultisigProposerService interface {
	// CreateProposeTransaction은 Propose 트랜잭션을 생성하고 CID를 반환합니다.
	CreateProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (txCID string, err error)
}

// MultisigApproverService는 멀티시그 Approve 트랜잭션 생성 인터페이스입니다.
type MultisigApproverService interface {
	// CreateApproveTransaction은 Approve 트랜잭션을 생성하고 CID를 반환합니다.
	CreateApproveTransaction(ctx context.Context, network, currency, txID string) (txCID string, err error)
}

// NewAdminWithdrawService는 새로운 AdminWithdrawService를 생성합니다.
func NewAdminWithdrawService(
	db *database.Connection,
	logger logger.Logger,
	msigQueueRepo *repository.MsigTransactionQueueRepository,
	transactionRecordRepo repository.TransactionRecordRepository,
	taskRepo *repository.TaskRepository,
	companyFeeRepo *repository.CompanyFeeRepository,
	supportedAssetsRepo *repository.SupportedAssetsRepository,
	companyMsigRepo *repository.CompanyMsigRepository,
	multisigProposerService MultisigProposerService,
	multisigApproverService MultisigApproverService,
) (*AdminWithdrawService, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &AdminWithdrawService{
		db:                      db,
		logger:                  logger,
		msigQueueRepo:           msigQueueRepo,
		transactionRecordRepo:   transactionRecordRepo,
		taskRepo:                taskRepo,
		companyFeeRepo:          companyFeeRepo,
		supportedAssetsRepo:     supportedAssetsRepo,
		companyMsigRepo:         companyMsigRepo,
		multisigProposerService: multisigProposerService,
		multisigApproverService: multisigApproverService,
	}, nil
}

// ProposeWithdraw는 1차 승인(Propose)을 처리합니다.
func (s *AdminWithdrawService) ProposeWithdraw(ctx context.Context, txUUID string) error {
	s.logger.Info("출금 1차 승인(Propose) 시작", map[string]interface{}{
		"tx_uuid": txUUID,
	})

	// 1. DB 트랜잭션 시작
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 2. msig_transaction_queue 조회
	msigQueue, err := s.msigQueueRepo.GetByTxUUID(ctx, txUUID)
	if err != nil {
		return fmt.Errorf("msig_transaction_queue 조회 실패: %w", err)
	}

	// 3. transaction_records 상태 업데이트 -> "pending_propose_withdraw"
	if err := s.updateTransactionRecordStatus(ctx, tx, msigQueue.Network, msigQueue.Currency, txUUID, "pending_propose_withdraw"); err != nil {
		return fmt.Errorf("transaction_record 상태 업데이트 실패: %w", err)
	}

	// 4. company_fee 조회 (수수료 차감용)
	companyFee, err := s.companyFeeRepo.GetByCurrency(ctx, msigQueue.Currency)
	if err != nil {
		return fmt.Errorf("company_fee 조회 실패: %w", err)
	}

	// 5. supported_asset 조회 (decimals 정보)
	supportedAsset, err := s.supportedAssetsRepo.GetSupportedAsset(ctx, msigQueue.Network, msigQueue.Currency)
	if err != nil {
		return fmt.Errorf("supported_asset 조회 실패: %w", err)
	}

	// 6. 실제 전송 금액 계산 (요청 금액 - 수수료)
	requestedAmount, err := decimal.NewFromString(msigQueue.RequestedAmount)
	if err != nil {
		return fmt.Errorf("요청 금액 파싱 실패: %w", err)
	}

	withdrawFeeShifted := companyFee.CurrentWithdrawFee.Shift(-int32(supportedAsset.Decimals))
	actualAmount := requestedAmount.Sub(withdrawFeeShifted)
	actualAmountShifted := actualAmount.Shift(int32(supportedAsset.Decimals))

	s.logger.Debug("전송 금액 계산", map[string]interface{}{
		"requested_amount": requestedAmount.String(),
		"withdraw_fee":     withdrawFeeShifted.String(),
		"actual_amount":    actualAmount.String(),
		"actual_shifted":   actualAmountShifted.String(),
	})

	// 7. Propose 트랜잭션 생성 (네트워크별 처리)
	txMessage, err := s.multisigProposerService.CreateProposeTransaction(
		ctx,
		msigQueue.Network,
		msigQueue.Currency,
		msigQueue.ToAddress,
		actualAmountShifted.String(),
	)
	if err != nil {
		return fmt.Errorf("Propose 트랜잭션 생성 실패: %w", err)
	}

	s.logger.Info("Propose 트랜잭션 생성 완료", map[string]interface{}{
		"tx_uuid":    txUUID,
		"tx_message": txMessage,
	})

	// 8. msig_transaction_queue 상태 업데이트 -> "pending_propose"
	// TxID 필드에 생성된 트랜잭션 CID 저장
	msigQueue.TxID = txMessage
	msigQueue.ApprovalStatus = "pending_propose"
	if err := s.msigQueueRepo.Update(ctx, msigQueue); err != nil {
		return fmt.Errorf("msig_transaction_queue 업데이트 실패: %w", err)
	}

	// 9. syncer_task 큐에 등록 (TaskTypeLpApprove = Propose에 해당)
	task := &repository.Task{
		UUID:        txUUID,
		Type:        repository.TaskTypeLpApprove, // Propose 단계
		Network:     msigQueue.Network,
		FromAddress: msigQueue.FromAddress,
		ToAddress:   msigQueue.ToAddress,
		Amount:      actualAmountShifted.String(),
		TaskStatus:  repository.TaskStatusPending,
		RetryCount:  0,
		MaxRetries:  3,
		TxHash:      &txMessage,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.taskRepo.Insert(ctx, task); err != nil {
		return fmt.Errorf("syncer_task 생성 실패: %w", err)
	}

	// 10. 커밋
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}

	s.logger.Info("출금 1차 승인(Propose) 완료", map[string]interface{}{
		"tx_uuid":    txUUID,
		"tx_message": txMessage,
	})

	return nil
}

// ApproveWithdraw는 2차 승인(Approve)을 처리합니다.
func (s *AdminWithdrawService) ApproveWithdraw(ctx context.Context, txUUID string) error {
	s.logger.Info("출금 2차 승인(Approve) 시작", map[string]interface{}{
		"tx_uuid": txUUID,
	})

	// 1. DB 트랜잭션 시작
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("트랜잭션 시작 실패: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 2. msig_transaction_queue 조회
	msigQueue, err := s.msigQueueRepo.GetByTxUUID(ctx, txUUID)
	if err != nil {
		return fmt.Errorf("msig_transaction_queue 조회 실패: %w", err)
	}

	// 3. Propose 단계가 완료되었는지 확인
	if msigQueue.TxID == "" {
		return fmt.Errorf("Propose 단계가 완료되지 않았습니다 (TxID가 없습니다)")
	}

	// 4. transaction_records 상태 업데이트 -> "pending_approve_withdraw"
	if err := s.updateTransactionRecordStatus(ctx, tx, msigQueue.Network, msigQueue.Currency, txUUID, "pending_approve_withdraw"); err != nil {
		return fmt.Errorf("transaction_record 상태 업데이트 실패: %w", err)
	}

	// 5. Approve 트랜잭션 생성 (네트워크별 처리)
	txMessage, err := s.multisigApproverService.CreateApproveTransaction(
		ctx,
		msigQueue.Network,
		msigQueue.Currency,
		msigQueue.TxID, // Propose 단계에서 생성된 TxID
	)
	if err != nil {
		return fmt.Errorf("Approve 트랜잭션 생성 실패: %w", err)
	}

	s.logger.Info("Approve 트랜잭션 생성 완료", map[string]interface{}{
		"tx_uuid":    txUUID,
		"tx_message": txMessage,
	})

	// 6. msig_transaction_queue 상태 업데이트 -> "pending_approve"
	msigQueue.ApprovalStatus = "pending_approve"
	if err := s.msigQueueRepo.Update(ctx, msigQueue); err != nil {
		return fmt.Errorf("msig_transaction_queue 업데이트 실패: %w", err)
	}

	// 7. syncer_task 큐에 등록 (TaskTypeMultisigApprove = Approve에 해당)
	task := &repository.Task{
		UUID:        txUUID,
		Type:        repository.TaskTypeMultisigApprove, // Approve 단계
		Network:     msigQueue.Network,
		FromAddress: msigQueue.FromAddress,
		ToAddress:   msigQueue.ToAddress,
		Amount:      msigQueue.RequestedAmount,
		TaskStatus:  repository.TaskStatusPending,
		RetryCount:  0,
		MaxRetries:  3,
		TxHash:      &txMessage,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.taskRepo.Insert(ctx, task); err != nil {
		return fmt.Errorf("syncer_task 생성 실패: %w", err)
	}

	// 8. 커밋
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("트랜잭션 커밋 실패: %w", err)
	}

	s.logger.Info("출금 2차 승인(Approve) 완료", map[string]interface{}{
		"tx_uuid":    txUUID,
		"tx_message": txMessage,
	})

	return nil
}

// updateTransactionRecordStatus는 transaction_record의 상태를 업데이트합니다.
func (s *AdminWithdrawService) updateTransactionRecordStatus(
	ctx context.Context,
	tx *sql.Tx,
	network, currency, txUUID, status string,
) error {
	// transaction_records 테이블의 status 컬럼을 업데이트
	query := `
		UPDATE transaction_records
		SET status = ?, updated_at = ?
		WHERE tx_uuid = ? AND network = ? AND currency = ?
	`

	_, err := tx.ExecContext(ctx, query, status, time.Now(), txUUID, network, currency)
	if err != nil {
		s.logger.Error("transaction_record 상태 업데이트 실패", err, map[string]interface{}{
			"tx_uuid":  txUUID,
			"network":  network,
			"currency": currency,
			"status":   status,
		})
		return fmt.Errorf("transaction_record 상태 업데이트 실패: %w", err)
	}

	s.logger.Debug("transaction_record 상태 업데이트 완료", map[string]interface{}{
		"tx_uuid":  txUUID,
		"network":  network,
		"currency": currency,
		"status":   status,
	})

	return nil
}
