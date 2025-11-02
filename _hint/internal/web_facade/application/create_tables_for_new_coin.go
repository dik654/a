package application

import (
	"context"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	infos_repository "fm-go-rpc/internal/web_facade/repository/infos"
	total_company_balance_info_repository "fm-go-rpc/internal/web_facade/repository/total_company_balance_info"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	user_periodic_records_repository "fm-go-rpc/internal/web_facade/repository/user_periodic_records"
	"fm-go-rpc/types"
	"fmt"

	"github.com/shopspring/decimal"
)

func CreateTablesForNewCoin(ctx context.Context, network, currency string) (err error) {
	tx, err := types.DB.Begin()
	if err != nil {
		return fmt.Errorf("db transaction: %w", err)
	}

	// 트랜잭션 기반 테이블 생성
	createFuncs := []func(context.Context, string, string) error{
		transaction_records_repository.CreateTransactionRecordsTable,
		transaction_records_repository.CreateDepositTransactionRecordsTable,
		transaction_records_repository.CreateWithdrawTransactionRecordsTable,
		// transaction_records_repository.CreateBorrowTransactionRecordsTable,
		// transaction_records_repository.CreateRepayFeeTransactionRecordsTable,
		// transaction_records_repository.CreateRepayPrincipalTransactionRecordsTable,
		transaction_records_repository.CreateCompanyTransactionRecordsTable,
		transaction_records_repository.CreateCompanyFeeRecordsTable,
		user_periodic_records_repository.CreateUserPeriodicRecordsTable,
	}

	for _, f := range createFuncs {
		if err = f(ctx, network, currency); err != nil {
			_ = tx.Rollback()
			_ = cleanupTables(ctx, network, currency) // 트랜잭션 바깥에서 호출됨
			return err
		}
	}

	// if err := infos_repository.InsertTotalBorrowInfo(tx, &models.TotalBorrowInfo{
	// 	CreatedAt:               time.Now(),
	// 	Network:                 network,
	// 	Currency:                currency,
	// 	TotalBorrowed:           decimal.New(0, 0),
	// 	TotalLockedPrincipal:    decimal.New(0, 0),
	// 	TotalRepayablePrincipal: decimal.New(0, 0),
	// 	TotalRepayFees:          decimal.New(0, 0),
	// 	TotalRepayableFees:      decimal.New(0, 0),
	// 	TotalRepaidFees:         decimal.New(0, 0),
	// }); err != nil {
	// 	_ = tx.Rollback()
	// 	_ = cleanupTables(network, currency)
	// 	return fmt.Errorf("insert_total_borrow_info: %w", err)
	// }

	if err := infos_repository.InsertTotalDepositInfo(ctx, tx, &models.TotalDepositInfo{
		Network:             network,
		Currency:            currency,
		TotalBalance:        decimal.New(0, 0),
		LockedDeposit:       decimal.New(0, 0),
		WithdrawableBalance: decimal.New(0, 0),
	}); err != nil {
		_ = tx.Rollback()
		_ = cleanupTables(ctx, network, currency)
		return fmt.Errorf("insert_total_deposit_info: %w", err)
	}

	if err := total_company_balance_info_repository.InitTotalCompanyBalanceInfo(ctx, network, currency); err != nil {
		_ = tx.Rollback()
		_ = cleanupTables(ctx, network, currency)
		return fmt.Errorf("init_total_company_balance_info: %w", err)
	}

	if err := tx.Commit(); err != nil {
		_ = cleanupTables(ctx, network, currency)
		return fmt.Errorf("db transaction commit: %w", err)
	}

	return nil
}

func cleanupTables(ctx context.Context, network, currency string) error {
	tableNames := []string{
		"transaction_records",
		"deposit_transaction_records",
		"withdraw_transaction_records",
		// "borrow_transaction_records",
		// "repay_fee_transaction_records",
		// "repay_principal_transaction_records",
		"company_transaction_records",
		"company_fee_records",
		"user_periodic_records",
	}

	for _, name := range tableNames {
		fullTableName := repository.BuildTableName(network, currency, name)
		query := fmt.Sprintf("DROP TABLE IF EXISTS %s;", fullTableName)
		if _, err := types.DB.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("failed to drop table %s: %w", fullTableName, err)
		}
	}

	return nil
}
