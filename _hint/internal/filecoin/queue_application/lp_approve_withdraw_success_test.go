package queue_application

import (
	"context"
	"database/sql"
	"testing"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	web_facade_models "fm-go-rpc/internal/web_facade/models"
	infos_repository "fm-go-rpc/internal/web_facade/repository/infos"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/shopspring/decimal"
)

func TestLpApproveWithdrawSuccess_GasFeeConversion(t *testing.T) {
	origCheckStateReplay := checkStateReplay
	origGetWithdraw := getWithdrawTransactionByTxUuid
	origUpdateTx := updateTransactionRecordByTxUuid
	origUpdateApprove := updateApproveWithdrawTransactionRecordByTxUuid
	origGetMsig := getMsigTransactionQueueByTxUuid
	origDeleteMsig := deleteMsigTransactionQueueByTxUuid
	origIncrementUser := incrementUserDepositFields
	origIncrementTotal := incrementTotalDepositInfoFields
	origInsertCompanyFee := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance
	defer func() {
		checkStateReplay = origCheckStateReplay
		getWithdrawTransactionByTxUuid = origGetWithdraw
		updateTransactionRecordByTxUuid = origUpdateTx
		updateApproveWithdrawTransactionRecordByTxUuid = origUpdateApprove
		getMsigTransactionQueueByTxUuid = origGetMsig
		deleteMsigTransactionQueueByTxUuid = origDeleteMsig
		incrementUserDepositFields = origIncrementUser
		incrementTotalDepositInfoFields = origIncrementTotal
		insertCompanyFeeRecord = origInsertCompanyFee
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	checkStateReplay = func(ctx context.Context, msgCid string) (*lotustypes.ReplayResult, error) {
		return &lotustypes.ReplayResult{
			GasCost: lotustypes.GasCost{
				TotalCost: "1230000000000000000", // 1.23 FIL
			},
		}, nil
	}

	withdrawRecord := &web_facade_models.WithdrawTransactionRecord{
		RequestedAmount: decimal.RequireFromString("10"),
		CompanyFee:      decimal.RequireFromString("0.5"),
	}

	getWithdrawTransactionByTxUuid = func(ctx context.Context, network, currency, txUUID string) (*web_facade_models.WithdrawTransactionRecord, string, error) {
		return withdrawRecord, "user-uuid", nil
	}

	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, status, reason string) error {
		if status != "success_approve" {
			t.Fatalf("unexpected status: %s", status)
		}
		return nil
	}

	var feePointer *decimal.Decimal
	updateApproveWithdrawTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, confirmedAt time.Time, confirmedTxHash, confirmedReason string, additionalFee *decimal.Decimal) error {
		feePointer = additionalFee
		return nil
	}

	getMsigTransactionQueueByTxUuid = func(ctx context.Context, tx *sql.Tx, txUUID string) (*web_facade_models.MsigTransactionQueue, error) {
		return &web_facade_models.MsigTransactionQueue{}, nil
	}
	deleteMsigTransactionQueueByTxUuid = func(ctx context.Context, tx *sql.Tx, txUUID string) error {
		return nil
	}
	incrementUserDepositFields = func(ctx context.Context, tx *sql.Tx, userUUID, network, currency string, fields map[string]decimal.Decimal) error {
		return nil
	}
	incrementTotalDepositInfoFields = func(ctx context.Context, tx *sql.Tx, network, currency string, fields map[string]decimal.Decimal, opts ...infos_repository.TotalIncOption) error {
		return nil
	}

	var capturedCompanyFee decimal.Decimal
	var capturedTxFee decimal.Decimal
	insertCompanyFeeRecord = func(ctx context.Context, tx *sql.Tx, network, currency string, record *web_facade_models.CompanyFeeRecord) error {
		capturedCompanyFee = record.CompanyFee
		capturedTxFee = record.TxFee
		return nil
	}
	incrementTotalCompanyBalance = func(ctx context.Context, tx *sql.Tx, network, currency string, companyFee, txFee decimal.Decimal) error {
		if !companyFee.Equal(decimal.RequireFromString("0.5")) {
			t.Fatalf("company fee mismatch: %s", companyFee.String())
		}
		if !txFee.Equal(decimal.RequireFromString("1.23")) {
			t.Fatalf("tx fee mismatch: %s", txFee.String())
		}
		return nil
	}

	task := queue_models.SyncerTask{
		TxVariables: map[string]interface{}{
			"txUuid":   "uuid-123",
			"network":  "FIL",
			"currency": "FIL",
		},
		TxMessage: sql.NullString{String: "bafy...", Valid: true},
	}

	_, err := LpApproveWithdrawSuccess(context.Background(), nil, &lotustypes.MessageReceipt{}, nil, nil, nil, task)
	if err != nil {
		t.Fatalf("LpApproveWithdrawSuccess returned error: %v", err)
	}

	if feePointer == nil || !feePointer.Equal(decimal.RequireFromString("1.23")) {
		t.Fatalf("expected fee pointer to be 1.23, got %+v", feePointer)
	}
	if !capturedTxFee.Equal(decimal.RequireFromString("1.23")) {
		t.Fatalf("inserted tx fee mismatch: %s", capturedTxFee.String())
	}
	if !capturedCompanyFee.Equal(decimal.RequireFromString("0.5")) {
		t.Fatalf("inserted company fee mismatch: %s", capturedCompanyFee.String())
	}
}
