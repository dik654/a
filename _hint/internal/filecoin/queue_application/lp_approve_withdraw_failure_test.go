package queue_application

import (
	"context"
	"database/sql"
	"testing"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	web_facade_models "fm-go-rpc/internal/web_facade/models"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
	"github.com/filecoin-project/go-state-types/exitcode"
	"github.com/shopspring/decimal"
)

func TestLpApproveWithdrawFailure_GasFeeAndReason(t *testing.T) {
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
			GasCost: lotustypes.GasCost{TotalCost: "1000000000000000000"},
		}, nil
	}

	var capturedStatus string
	var capturedReason string
	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, status, reason string) error {
		capturedStatus = status
		capturedReason = reason
		return nil
	}

	var withdrawFee *decimal.Decimal
	updateApproveWithdrawTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, finalizedAt time.Time, txHash, reason string, fee *decimal.Decimal) error {
		withdrawFee = fee
		return nil
	}

	var deletedTxUUID string
	deleteMsigTransactionQueueByTxUuid = func(ctx context.Context, tx *sql.Tx, txUUID string) error {
		deletedTxUUID = txUUID
		return nil
	}

	var companyRecord *web_facade_models.CompanyFeeRecord
	insertCompanyFeeRecord = func(ctx context.Context, tx *sql.Tx, network, currency string, record *web_facade_models.CompanyFeeRecord) error {
		companyRecord = record
		return nil
	}

	var companyDelta, feeDelta decimal.Decimal
	incrementTotalCompanyBalance = func(ctx context.Context, tx *sql.Tx, network, currency string, companyFeeDelta, txFee decimal.Decimal) error {
		companyDelta = companyFeeDelta
		feeDelta = txFee
		return nil
	}

	task := queue_models.SyncerTask{
		TxVariables: map[string]interface{}{
			"txUuid":   "withdraw-fail",
			"network":  "FIL",
			"currency": "FIL",
		},
		TxMessage: sql.NullString{String: "bafy-withdraw", Valid: true},
	}

	approveReturn := &multisig.ApproveReturn{Code: exitcode.ExitCode(32)}
	reasonSuffix := "2001"

	if _, err := LpApproveWithdrawFailure(context.Background(), nil, &lotustypes.MessageReceipt{}, nil, approveReturn, []byte{0x20, 0x01}, task); err != nil {
		t.Fatalf("LpApproveWithdrawFailure returned error: %v", err)
	}

	if capturedStatus != "failed_approve_withdraw" {
		t.Fatalf("unexpected status: %s", capturedStatus)
	}
	expectedReason := approveReturn.Code.String() + ":" + reasonSuffix
	if capturedReason != expectedReason {
		t.Fatalf("reason mismatch: got %s want %s", capturedReason, expectedReason)
	}
	expectedFee := decimal.RequireFromString("1")
	if withdrawFee == nil || !withdrawFee.Equal(expectedFee) {
		t.Fatalf("withdraw fee mismatch: %v", withdrawFee)
	}
	if deletedTxUUID != "withdraw-fail" {
		t.Fatalf("msig delete called with %s", deletedTxUUID)
	}
	if companyRecord == nil {
		t.Fatalf("expected company fee record to be inserted")
	}
	if companyRecord.TxType != "failed_approve_withdraw" {
		t.Fatalf("unexpected tx type: %s", companyRecord.TxType)
	}
	if !companyRecord.TxFee.Equal(expectedFee) {
		t.Fatalf("company record tx fee mismatch: %s", companyRecord.TxFee.String())
	}
	if !companyDelta.Equal(decimal.Zero) {
		t.Fatalf("company fee delta should stay zero, got %s", companyDelta.String())
	}
	if !feeDelta.Equal(expectedFee) {
		t.Fatalf("fee delta mismatch: %s", feeDelta.String())
	}
}
