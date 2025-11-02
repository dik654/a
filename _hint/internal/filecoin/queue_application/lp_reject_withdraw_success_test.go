package queue_application

import (
	"context"
	"database/sql"
	"testing"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	web_facade_models "fm-go-rpc/internal/web_facade/models"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/shopspring/decimal"
)

func TestLpRejectWithdrawSuccess_GasFeeScaling(t *testing.T) {
	origCheckStateReplay := checkStateReplay
	origUpdateTx := updateTransactionRecordByTxUuid
	origUpdateWithdraw := updateApproveWithdrawTransactionRecordByTxUuid
	origDeleteMsig := deleteMsigTransactionQueueByTxUuid
	origInsertCompany := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance

	defer func() {
		checkStateReplay = origCheckStateReplay
		updateTransactionRecordByTxUuid = origUpdateTx
		updateApproveWithdrawTransactionRecordByTxUuid = origUpdateWithdraw
		deleteMsigTransactionQueueByTxUuid = origDeleteMsig
		insertCompanyFeeRecord = origInsertCompany
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	checkStateReplay = func(ctx context.Context, msgCid string) (*lotustypes.ReplayResult, error) {
		return &lotustypes.ReplayResult{
			GasCost: lotustypes.GasCost{TotalCost: "1500000000000000000"},
		}, nil
	}

	var status string
	var reason string
	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, newStatus, newReason string) error {
		status = newStatus
		reason = newReason
		return nil
	}

	var fee *decimal.Decimal
	updateApproveWithdrawTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, finalizedAt time.Time, txHash, rejectReason string, additionalFee *decimal.Decimal) error {
		fee = additionalFee
		return nil
	}

	var deletedUUID string
	deleteMsigTransactionQueueByTxUuid = func(ctx context.Context, tx *sql.Tx, txUUID string) error {
		deletedUUID = txUUID
		return nil
	}

	var companyRecord *web_facade_models.CompanyFeeRecord
	insertCompanyFeeRecord = func(ctx context.Context, tx *sql.Tx, network, currency string, record *web_facade_models.CompanyFeeRecord) error {
		companyRecord = record
		return nil
	}

	var companyDelta, txFeeDelta decimal.Decimal
	incrementTotalCompanyBalance = func(ctx context.Context, tx *sql.Tx, network, currency string, companyFeeDelta, txFee decimal.Decimal) error {
		companyDelta = companyFeeDelta
		txFeeDelta = txFee
		return nil
	}

	task := queue_models.SyncerTask{
		TxVariables: map[string]interface{}{
			"txUuid":       "reject-uuid",
			"network":      "FIL",
			"currency":     "FIL",
			"rejectReason": "insufficient funds",
		},
		TxMessage: sql.NullString{String: "bafy-reject", Valid: true},
	}

	if _, err := LpRejectWithdrawSuccess(context.Background(), nil, &lotustypes.MessageReceipt{}, nil, nil, nil, task); err != nil {
		t.Fatalf("LpRejectWithdrawSuccess returned error: %v", err)
	}

	if status != "success_reject" {
		t.Fatalf("unexpected status: %s", status)
	}
	if reason != "insufficient funds" {
		t.Fatalf("reject reason mismatch: %s", reason)
	}
	expectedFee := decimal.RequireFromString("1.5")
	if fee == nil || !fee.Equal(expectedFee) {
		t.Fatalf("expected fee 1.5 FIL, got %v", fee)
	}
	if deletedUUID != "reject-uuid" {
		t.Fatalf("delete msig called with %s", deletedUUID)
	}
	if companyRecord == nil {
		t.Fatalf("expected company fee record to be created")
	}
	if companyRecord.TxType != "success_reject_withdraw" {
		t.Fatalf("unexpected tx type: %s", companyRecord.TxType)
	}
	if !companyRecord.TxFee.Equal(expectedFee) {
		t.Fatalf("company fee mismatch: %s", companyRecord.TxFee.String())
	}
	if !companyDelta.Equal(decimal.Zero) {
		t.Fatalf("company fee delta should remain zero, got %s", companyDelta.String())
	}
	if !txFeeDelta.Equal(expectedFee) {
		t.Fatalf("tx fee delta mismatch: %s", txFeeDelta.String())
	}
}
