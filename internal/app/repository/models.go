package repository

import (
	"time"
)

// TaskStatus는 작업 상태를 나타내는 타입입니다.
type TaskStatus int

const (
	// TaskStatusPending은 대기 중인 작업입니다.
	TaskStatusPending TaskStatus = iota
	// TaskStatusProcessing은 처리 중인 작업입니다.
	TaskStatusProcessing
	// TaskStatusWatching은 감시 중인 작업입니다.
	TaskStatusWatching
	// TaskStatusDone은 완료된 작업입니다.
	TaskStatusDone
	// TaskStatusFailed는 실패한 작업입니다.
	TaskStatusFailed
)

// String은 TaskStatus를 문자열로 변환합니다.
func (s TaskStatus) String() string {
	switch s {
	case TaskStatusPending:
		return "pending"
	case TaskStatusProcessing:
		return "processing"
	case TaskStatusWatching:
		return "watching"
	case TaskStatusDone:
		return "done"
	case TaskStatusFailed:
		return "failed"
	default:
		return "unknown"
	}
}

// TaskType는 작업 타입을 나타내는 타입입니다.
type TaskType int

const (
	// TaskTypeUserPoolDeposit은 사용자 풀 입금 작업입니다.
	TaskTypeUserPoolDeposit TaskType = iota
	// TaskTypeUserPoolWithdraw은 사용자 풀 출금 작업입니다.
	TaskTypeUserPoolWithdraw
	// TaskTypeLpApprove은 LP 승인 작업입니다.
	TaskTypeLpApprove
	// TaskTypeLpDeposit은 LP 입금 작업입니다.
	TaskTypeLpDeposit
	// TaskTypeLpWithdraw은 LP 출금 작업입니다.
	TaskTypeLpWithdraw
	// TaskTypeMultisigApprove은 멀티시그 승인 작업입니다.
	TaskTypeMultisigApprove
)

// String은 TaskType을 문자열로 변환합니다.
func (t TaskType) String() string {
	switch t {
	case TaskTypeUserPoolDeposit:
		return "user_pool_deposit"
	case TaskTypeUserPoolWithdraw:
		return "user_pool_withdraw"
	case TaskTypeLpApprove:
		return "lp_approve"
	case TaskTypeLpDeposit:
		return "lp_deposit"
	case TaskTypeLpWithdraw:
		return "lp_withdraw"
	case TaskTypeMultisigApprove:
		return "multisig_approve"
	default:
		return "unknown"
	}
}

// Task는 작업을 나타내는 구조체입니다. (syncer_task 테이블 구조에 맞춤)
type Task struct {
	ID                int64      `json:"id" db:"syncer_task_id"`
	RetryCount        int        `json:"retry_count" db:"retry_count"`
	TxUUID            string     `json:"tx_uuid" db:"tx_uuid"`
	TxType            TaskType   `json:"tx_type" db:"tx_type"`
	TxMessage         *string    `json:"tx_message" db:"tx_message"`
	TaskStatus        TaskStatus `json:"task_status" db:"task_status"`
	TxVariables       string     `json:"tx_variables" db:"tx_variables"`
	TaskPayload       *string    `json:"task_payload" db:"task_payload"`
	TxCurrency        string     `json:"tx_currency" db:"tx_currency"`
	TxFrom            *string    `json:"tx_from" db:"tx_from"`
	TxNetwork         string     `json:"tx_network" db:"tx_network"`
	ConfirmationBlock *int64     `json:"confirmation_block" db:"confirmation_block"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updated_at"`

	// 새로 추가된 필드들
	StartedAt   *time.Time `json:"started_at" db:"started_at"`
	CompletedAt *time.Time `json:"completed_at" db:"completed_at"`
	TxHash      *string    `json:"tx_hash" db:"tx_hash"`
	BlockNumber *uint64    `json:"block_number" db:"block_number"`
	MaxRetries  int        `json:"max_retries" db:"max_retries"`
	ToAddress   string     `json:"to_address" db:"to_address"`
	Amount      string     `json:"amount" db:"amount"`
	ErrorMsg    *string    `json:"error_msg" db:"error_msg"`

	// 호환성을 위한 필드들
	UUID        string     `json:"uuid" db:"-"`         // TxUUID와 동일
	FromAddress string     `json:"from_address" db:"-"` // TxFrom과 동일
	Network     string     `json:"network" db:"-"`      // TxNetwork와 동일
	Status      TaskStatus `json:"status" db:"-"`       // TaskStatus와 동일
	Type        TaskType   `json:"type" db:"-"`         // TxType과 동일
}

// TransactionRecord는 트랜잭션 기록을 나타내는 구조체입니다.
// 실제 DB 테이블 구조에 맞춤: {network}_{currency}_transaction_records
// 컬럼: id, tx_uuid, user_uuid, type, status, reason, created_at, tx_hash, amount
type TransactionRecord struct {
	ID        int64     `json:"id" db:"id"`
	TxUUID    string    `json:"tx_uuid" db:"tx_uuid"`
	UserUUID  string    `json:"user_uuid" db:"user_uuid"`
	Type      string    `json:"type" db:"type"`
	Status    string    `json:"status" db:"status"`
	Reason    *string   `json:"reason" db:"reason"`
	TxHash    string    `json:"tx_hash" db:"tx_hash"`
	Amount    string    `json:"amount" db:"amount"` // DECIMAL이지만 string으로 처리
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// DepositTransactionRecord는 입금 트랜잭션 기록을 나타내는 구조체입니다.
// 실제 DB 테이블 구조에 맞춤: {network}_{currency}_deposit_transaction_records
// 컬럼: id, tx_uuid, created_at, transfer_id, from_address, to_address,
//
//	requested_amount, executed_amount, company_fee, tx_fee,
//	confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price
type DepositTransactionRecord struct {
	ID                int64      `json:"id" db:"id"`
	TxUUID            string     `json:"tx_uuid" db:"tx_uuid"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	TransferID        string     `json:"transfer_id" db:"transfer_id"`
	FromAddress       string     `json:"from_address" db:"from_address"`
	ToAddress         string     `json:"to_address" db:"to_address"`
	RequestedAmount   string     `json:"requested_amount" db:"requested_amount"` // DECIMAL이지만 string으로 처리
	ExecutedAmount    string     `json:"executed_amount" db:"executed_amount"`   // DECIMAL이지만 string으로 처리
	CompanyFee        string     `json:"company_fee" db:"company_fee"`           // DECIMAL이지만 string으로 처리
	TxFee             string     `json:"tx_fee" db:"tx_fee"`                     // DECIMAL이지만 string으로 처리
	ConfirmedAt       *time.Time `json:"confirmed_at" db:"confirmed_at"`
	ConfirmedTxHash   *string    `json:"confirmed_tx_hash" db:"confirmed_tx_hash"`
	ConfirmedTxReason *string    `json:"confirmed_tx_reason" db:"confirmed_tx_reason"`
	TradePrice        *string    `json:"trade_price" db:"trade_price"` // DECIMAL이지만 string으로 처리
}

// WithdrawTransactionRecord는 출금 트랜잭션 기록을 나타내는 구조체입니다.
// 실제 DB 테이블 구조에 맞춤: {network}_{currency}_withdraw_transaction_records
// 컬럼: id, tx_uuid, created_at, transfer_id, from_address, to_address,
//
//	requested_amount, executed_amount, company_fee, tx_fee,
//	proposed_at, proposed_tx_hash, proposed_tx_reason,
//	confirmed_at, confirmed_tx_hash, confirmed_tx_reason, trade_price, high_value_reason
type WithdrawTransactionRecord struct {
	ID                int64      `json:"id" db:"id"`
	TxUUID            string     `json:"tx_uuid" db:"tx_uuid"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
	TransferID        string     `json:"transfer_id" db:"transfer_id"`
	FromAddress       string     `json:"from_address" db:"from_address"`
	ToAddress         string     `json:"to_address" db:"to_address"`
	RequestedAmount   string     `json:"requested_amount" db:"requested_amount"` // DECIMAL이지만 string으로 처리
	ExecutedAmount    string     `json:"executed_amount" db:"executed_amount"`   // DECIMAL이지만 string으로 처리
	CompanyFee        string     `json:"company_fee" db:"company_fee"`           // DECIMAL이지만 string으로 처리
	TxFee             string     `json:"tx_fee" db:"tx_fee"`                     // DECIMAL이지만 string으로 처리
	ProposedAt        *time.Time `json:"proposed_at" db:"proposed_at"`
	ProposedTxHash    *string    `json:"proposed_tx_hash" db:"proposed_tx_hash"`
	ProposedTxReason  *string    `json:"proposed_tx_reason" db:"proposed_tx_reason"`
	ConfirmedAt       *time.Time `json:"confirmed_at" db:"confirmed_at"`
	ConfirmedTxHash   *string    `json:"confirmed_tx_hash" db:"confirmed_tx_hash"`
	ConfirmedTxReason *string    `json:"confirmed_tx_reason" db:"confirmed_tx_reason"`
	TradePrice        *string    `json:"trade_price" db:"trade_price"` // DECIMAL이지만 string으로 처리
	HighValueReason   *string    `json:"high_value_reason" db:"high_value_reason"`
}

// MsigTransactionQueue는 멀티시그 트랜잭션 큐를 나타내는 구조체입니다.
// 실제 DB 테이블 구조에 맞춤: msig_transaction_queue
// 컬럼: tx_uuid (PK), user_uuid, transfer_id, created_at, network, currency,
//
//	tx_type, opposite_vasp, tx_id, from_address, to_address,
//	requested_amount, trade_price, approval_status, high_value_withdrawal_reason
type MsigTransactionQueue struct {
	TxUUID                    string    `json:"tx_uuid" db:"tx_uuid"`
	UserUUID                  string    `json:"user_uuid" db:"user_uuid"`
	TransferID                string    `json:"transfer_id" db:"transfer_id"`
	CreatedAt                 time.Time `json:"created_at" db:"created_at"`
	Network                   string    `json:"network" db:"network"`
	Currency                  string    `json:"currency" db:"currency"`
	TxType                    string    `json:"tx_type" db:"tx_type"`
	OppositeVasp              string    `json:"opposite_vasp" db:"opposite_vasp"`
	TxID                      string    `json:"tx_id" db:"tx_id"`
	FromAddress               string    `json:"from_address" db:"from_address"`
	ToAddress                 string    `json:"to_address" db:"to_address"`
	RequestedAmount           string    `json:"requested_amount" db:"requested_amount"` // DECIMAL이지만 string으로 처리
	TradePrice                string    `json:"trade_price" db:"trade_price"`           // DECIMAL이지만 string으로 처리
	ApprovalStatus            string    `json:"approval_status" db:"approval_status"`
	HighValueWithdrawalReason string    `json:"high_value_withdrawal_reason" db:"high_value_withdrawal_reason"`
}

// TaskFilter는 작업 필터를 나타내는 구조체입니다.
type TaskFilter struct {
	Status      *TaskStatus `json:"status,omitempty"`
	Type        *TaskType   `json:"type,omitempty"`
	Network     *string     `json:"network,omitempty"`
	FromAddress *string     `json:"from_address,omitempty"`
	ToAddress   *string     `json:"to_address,omitempty"`
	Limit       int         `json:"limit"`
	Offset      int         `json:"offset"`
}

// TransactionRecordFilter는 트랜잭션 기록 필터를 나타내는 구조체입니다.
type TransactionRecordFilter struct {
	UserID      *string `json:"user_id,omitempty"`
	Type        *string `json:"type,omitempty"`
	Network     *string `json:"network,omitempty"`
	Status      *string `json:"status,omitempty"`
	FromAddress *string `json:"from_address,omitempty"`
	ToAddress   *string `json:"to_address,omitempty"`
	Limit       int     `json:"limit"`
	Offset      int     `json:"offset"`
}

// DepositTransactionRecordFilter는 입금 트랜잭션 기록 필터를 나타내는 구조체입니다.
type DepositTransactionRecordFilter struct {
	UserID      *string `json:"user_id,omitempty"`
	Network     *string `json:"network,omitempty"`
	Status      *string `json:"status,omitempty"`
	FromAddress *string `json:"from_address,omitempty"`
	ToAddress   *string `json:"to_address,omitempty"`
	Limit       int     `json:"limit"`
	Offset      int     `json:"offset"`
}

// WithdrawTransactionRecordFilter는 출금 트랜잭션 기록 필터를 나타내는 구조체입니다.
type WithdrawTransactionRecordFilter struct {
	UserID      *string `json:"user_id,omitempty"`
	Network     *string `json:"network,omitempty"`
	Status      *string `json:"status,omitempty"`
	FromAddress *string `json:"from_address,omitempty"`
	ToAddress   *string `json:"to_address,omitempty"`
	Limit       int     `json:"limit"`
	Offset      int     `json:"offset"`
}

// MsigTransactionQueueFilter는 멀티시그 트랜잭션 큐 필터를 나타내는 구조체입니다.
type MsigTransactionQueueFilter struct {
	UserUUID       *string `json:"user_uuid,omitempty"`
	Network        *string `json:"network,omitempty"`
	Currency       *string `json:"currency,omitempty"`
	TxType         *string `json:"tx_type,omitempty"`
	ApprovalStatus *string `json:"approval_status,omitempty"`
	FromAddress    *string `json:"from_address,omitempty"`
	ToAddress      *string `json:"to_address,omitempty"`
	Limit          int     `json:"limit"`
	Offset         int     `json:"offset"`
}
