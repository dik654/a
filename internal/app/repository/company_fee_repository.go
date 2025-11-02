package repository

import (
	"context"
	"database/sql"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"

	"github.com/shopspring/decimal"
)

// CompanyFeeInfo는 회사 수수료 정보를 나타내는 구조체입니다.
type CompanyFeeInfo struct {
	ID                 int64           `json:"id" db:"id"`
	Currency           string          `json:"currency" db:"currency"`
	CurrentDepositFee  decimal.Decimal `json:"current_deposit_fee" db:"current_deposit_fee"`
	CurrentBorrowFee   decimal.Decimal `json:"current_borrow_fee" db:"current_borrow_fee"`
	CurrentWithdrawFee decimal.Decimal `json:"current_withdraw_fee" db:"current_withdraw_fee"`
	CurrentRepayFee    decimal.Decimal `json:"current_repay_fee" db:"current_repay_fee"`
	StartAt            sql.NullTime    `json:"start_at" db:"start_at"`
	FutureDepositFee   sql.NullString  `json:"future_deposit_fee" db:"future_deposit_fee"`
	FutureBorrowFee    sql.NullString  `json:"future_borrow_fee" db:"future_borrow_fee"`
	FutureWithdrawFee  sql.NullString  `json:"future_withdraw_fee" db:"future_withdraw_fee"`
	FutureRepayFee     sql.NullString  `json:"future_repay_fee" db:"future_repay_fee"`
}

// CompanyFeeRepository는 회사 수수료 정보 데이터베이스 작업을 담당하는 구조체입니다.
type CompanyFeeRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewCompanyFeeRepository는 새로운 CompanyFeeRepository를 생성합니다.
func NewCompanyFeeRepository(db *database.Connection, logger logger.Logger) (*CompanyFeeRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &CompanyFeeRepository{
		db:     db,
		logger: logger,
	}, nil
}

// GetByCurrency는 통화로 회사 수수료 정보를 조회합니다.
func (r *CompanyFeeRepository) GetByCurrency(ctx context.Context, currency string) (*CompanyFeeInfo, error) {
	query := `
		SELECT id, currency, current_deposit_fee, current_borrow_fee, current_withdraw_fee, current_repay_fee,
		       start_at, future_deposit_fee, future_borrow_fee, future_withdraw_fee, future_repay_fee
		FROM company_fee_info
		WHERE currency = ?
		LIMIT 1
	`

	var fee CompanyFeeInfo
	err := r.db.QueryRowContext(ctx, query, currency).Scan(
		&fee.ID,
		&fee.Currency,
		&fee.CurrentDepositFee,
		&fee.CurrentBorrowFee,
		&fee.CurrentWithdrawFee,
		&fee.CurrentRepayFee,
		&fee.StartAt,
		&fee.FutureDepositFee,
		&fee.FutureBorrowFee,
		&fee.FutureWithdrawFee,
		&fee.FutureRepayFee,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("회사 수수료 정보 조회 실패", err, map[string]interface{}{
			"currency": currency,
		})
		return nil, fmt.Errorf("회사 수수료 정보 조회 실패: %w", err)
	}

	return &fee, nil
}
