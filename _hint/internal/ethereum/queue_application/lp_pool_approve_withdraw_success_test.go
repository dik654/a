package queue_application

import (
	"context"
	"database/sql"
	"math/big"
	"testing"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	web_facade_models "fm-go-rpc/internal/web_facade/models"
	infos_repository "fm-go-rpc/internal/web_facade/repository/infos"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

func TestLpPoolApproveWithdrawSuccess_GasFeeConversion(t *testing.T) {
	origGetSupportedAsset := getSupportedAsset
	origGetWithdraw := getWithdrawTransactionByTxUuid
	origUpdateTx := updateTransactionRecordByTxUuid
	origUpdateApprove := updateApproveWithdrawTransactionRecordByTxUuid
	origGetMsig := getMsigTransactionQueueByTxUuid
	origDeleteMsig := deleteMsigTransactionQueueByTxUuid
	origIncrementUser := incrementUserDepositFields
	origIncrementTotal := incrementTotalDepositInfoFields
	origInsertCompany := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance

	defer func() {
		getSupportedAsset = origGetSupportedAsset
		getWithdrawTransactionByTxUuid = origGetWithdraw
		updateTransactionRecordByTxUuid = origUpdateTx
		updateApproveWithdrawTransactionRecordByTxUuid = origUpdateApprove
		getMsigTransactionQueueByTxUuid = origGetMsig
		deleteMsigTransactionQueueByTxUuid = origDeleteMsig
		incrementUserDepositFields = origIncrementUser
		incrementTotalDepositInfoFields = origIncrementTotal
		insertCompanyFeeRecord = origInsertCompany
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	getSupportedAsset = func(ctx context.Context, network, currency string) (*web_facade_models.SupportedAsset, error) {
		return &web_facade_models.SupportedAsset{Decimals: 6}, nil
	}

	withdrawRecord := &web_facade_models.WithdrawTransactionRecord{
		RequestedAmount: decimal.RequireFromString("7.5"),
		CompanyFee:      decimal.RequireFromString("0.1"),
	}

	getWithdrawTransactionByTxUuid = func(ctx context.Context, network, currency, txUUID string) (*web_facade_models.WithdrawTransactionRecord, string, error) {
		return withdrawRecord, "user-eth", nil
	}

	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, status, reason string) error {
		if status != "approve_success" {
			t.Fatalf("unexpected status: %s", status)
		}
		return nil
	}

	var approveFee *decimal.Decimal
	updateApproveWithdrawTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, confirmedAt time.Time, confirmedTxHash, confirmedReason string, additionalFee *decimal.Decimal) error {
		approveFee = additionalFee
		return nil
	}

	getMsigTransactionQueueByTxUuid = func(ctx context.Context, tx *sql.Tx, txUUID string) (*web_facade_models.MsigTransactionQueue, error) {
		return &web_facade_models.MsigTransactionQueue{}, nil
	}
	deleteMsigTransactionQueueByTxUuid = func(ctx context.Context, tx *sql.Tx, txUUID string) error {
		return nil
	}

	incrementUserDepositFields = func(ctx context.Context, tx *sql.Tx, userUUID, network, currency string, fields map[string]decimal.Decimal) error {
		if v := fields["user_total_balance"]; !v.Equal(decimal.RequireFromString("-7.5")) {
			t.Fatalf("user total balance delta mismatch: %s", v.String())
		}
		return nil
	}

	incrementTotalDepositInfoFields = func(ctx context.Context, tx *sql.Tx, network, currency string, deltas map[string]decimal.Decimal, opts ...infos_repository.TotalIncOption) error {
		if v := deltas["total_balance"]; !v.Equal(decimal.RequireFromString("-7.5")) {
			t.Fatalf("total balance delta mismatch: %s", v.String())
		}
		return nil
	}

	var recordedCompanyFee decimal.Decimal
	var recordedTxFee decimal.Decimal
	insertCompanyFeeRecord = func(ctx context.Context, tx *sql.Tx, network, currency string, record *web_facade_models.CompanyFeeRecord) error {
		recordedCompanyFee = record.CompanyFee
		recordedTxFee = record.TxFee
		return nil
	}

	incrementTotalCompanyBalance = func(ctx context.Context, tx *sql.Tx, network, currency string, companyFee, txFee decimal.Decimal) error {
		if !companyFee.Equal(decimal.RequireFromString("0.1")) {
			t.Fatalf("company fee delta mismatch: %s", companyFee.String())
		}
		expected := decimal.RequireFromString("12345000")
		if !txFee.Equal(expected) {
			t.Fatalf("tx fee delta mismatch: %s", txFee.String())
		}
		return nil
	}

	receipt := &ethtypes.Receipt{
		GasUsed:           12345,
		EffectiveGasPrice: big.NewInt(1_000_000_000),
	}

	task := queue_models.SyncerTask{
		TxMessage: sql.NullString{String: "0xabc", Valid: true},
		TxVariables: map[string]interface{}{
			"txUuid":   "eth-uuid",
			"network":  "ETH",
			"currency": "USDC",
		},
	}

	if _, err := LpApproveWithdrawSuccess(context.Background(), nil, receipt, task); err != nil {
		t.Fatalf("LpApproveWithdrawSuccess returned error: %v", err)
	}

	if approveFee == nil || !approveFee.Equal(decimal.RequireFromString("12345000")) {
		t.Fatalf("approve fee mismatch: %+v", approveFee)
	}
	if !recordedCompanyFee.Equal(decimal.RequireFromString("0.1")) {
		t.Fatalf("recorded company fee mismatch: %s", recordedCompanyFee.String())
	}
	if !recordedTxFee.Equal(decimal.RequireFromString("12345000")) {
		t.Fatalf("recorded tx fee mismatch: %s", recordedTxFee.String())
	}
}
