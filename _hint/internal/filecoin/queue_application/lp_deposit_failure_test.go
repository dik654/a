package queue_application

import (
	"context"
	"database/sql"
	"testing"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	web_facade_models "fm-go-rpc/internal/web_facade/models"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/filecoin-project/go-state-types/exitcode"
	"github.com/shopspring/decimal"
)

func TestLpDepositFailure_GasFeeScaling(t *testing.T) {
	origCheckStateReplay := checkStateReplay
	origUpdateTx := updateTransactionRecordByTxUuid
	origUpdateDeposit := updateDepositTransactionRecordByTxUuid
	origInsertCompany := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance

	defer func() {
		checkStateReplay = origCheckStateReplay
		updateTransactionRecordByTxUuid = origUpdateTx
		updateDepositTransactionRecordByTxUuid = origUpdateDeposit
		insertCompanyFeeRecord = origInsertCompany
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	gasCost := "3000000000000000000" // 3 FIL

	checkStateReplay = func(ctx context.Context, msgCid string) (*lotustypes.ReplayResult, error) {
		return &lotustypes.ReplayResult{
			GasCost: lotustypes.GasCost{TotalCost: gasCost},
		}, nil
	}

	var capturedStatus string
	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, status, reason string) error {
		capturedStatus = status
		return nil
	}

	var depositFee *decimal.Decimal
	updateDepositTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, confirmedAt time.Time, confirmedTxHash, confirmedReason string, additionalFee *decimal.Decimal) error {
		depositFee = additionalFee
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
			"txUuid":   "dep-fail",
			"network":  "FIL",
			"currency": "FIL",
		},
		TxMessage: sql.NullString{String: "bafy-fail", Valid: true},
	}

	receipt := &lotustypes.MessageReceipt{ExitCode: exitcode.ExitCode(1)}

	if _, err := LpDepositFailure(context.Background(), nil, receipt, nil, nil, nil, task); err != nil {
		t.Fatalf("LpDepositFailure returned error: %v", err)
	}

	if capturedStatus != "failed_deposit" {
		t.Fatalf("unexpected status: %s", capturedStatus)
	}
	expectedFee := decimal.RequireFromString("3")
	if depositFee == nil || !depositFee.Equal(expectedFee) {
		t.Fatalf("expected deposit fee 3 FIL, got %v", depositFee)
	}
	if companyRecord == nil {
		t.Fatalf("expected company fee record to be created")
	}
	if companyRecord.TxType != "failed_deposit" {
		t.Fatalf("unexpected company tx type: %s", companyRecord.TxType)
	}
	if !companyRecord.TxFee.Equal(expectedFee) {
		t.Fatalf("company record tx fee mismatch: %s", companyRecord.TxFee.String())
	}
	if !companyDelta.Equal(decimal.Zero) {
		t.Fatalf("company fee delta should remain zero, got %s", companyDelta.String())
	}
	if !txFeeDelta.Equal(expectedFee) {
		t.Fatalf("tx fee delta mismatch: %s", txFeeDelta.String())
	}
}
