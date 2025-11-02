package queue_application

import (
	"context"
	"database/sql"
	"math/big"
	"testing"
	"time"

	queue_models "fm-go-rpc/internal/queue/models"
	web_facade_models "fm-go-rpc/internal/web_facade/models"

	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/shopspring/decimal"
)

func TestLpApproveWithdrawFailure_GasFeeScaling(t *testing.T) {
	origGetRevert := getRevertReason
	origUpdateTx := updateTransactionRecordByTxUuid
	origGetAsset := getSupportedAsset
	origUpdateWithdraw := updateApproveWithdrawTransactionRecordByTxUuid
	origDeleteMsig := deleteMsigTransactionQueueByTxUuid
	origInsertCompany := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance

	defer func() {
		getRevertReason = origGetRevert
		updateTransactionRecordByTxUuid = origUpdateTx
		getSupportedAsset = origGetAsset
		updateApproveWithdrawTransactionRecordByTxUuid = origUpdateWithdraw
		deleteMsigTransactionQueueByTxUuid = origDeleteMsig
		insertCompanyFeeRecord = origInsertCompany
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	getRevertReason = func(ctx context.Context, hash common.Hash) (string, error) {
		return "execution reverted: approve fail", nil
	}
	getSupportedAsset = func(ctx context.Context, network, currency string) (*web_facade_models.SupportedAsset, error) {
		return &web_facade_models.SupportedAsset{Decimals: 18}, nil
	}

	var status string
	var reason string
	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, newStatus, newReason string) error {
		status = newStatus
		reason = newReason
		return nil
	}

	var withdrawFee *decimal.Decimal
	updateApproveWithdrawTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, finalizedAt time.Time, txHash, failureReason string, fee *decimal.Decimal) error {
		withdrawFee = fee
		return nil
	}

	var deleted string
	deleteMsigTransactionQueueByTxUuid = func(ctx context.Context, tx *sql.Tx, txUUID string) error {
		deleted = txUUID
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

	receipt := &ethtypes.Receipt{
		GasUsed:           55_000,
		EffectiveGasPrice: big.NewInt(1_800_000_000),
	}

	task := queue_models.SyncerTask{
		TxVariables: map[string]interface{}{
			"txUuid":   "eth-approve-fail",
			"network":  "ETH",
			"currency": "ETH",
		},
		TxMessage: sql.NullString{String: "0xdeadbeef", Valid: true},
	}

	if _, err := LpApproveWithdrawFailure(context.Background(), nil, receipt, task); err != nil {
		t.Fatalf("LpApproveWithdrawFailure returned error: %v", err)
	}

	if status != "approve_failed" {
		t.Fatalf("unexpected status: %s", status)
	}
	if reason != "execution reverted: approve fail" {
		t.Fatalf("reason mismatch: %s", reason)
	}

	feeWei := big.NewInt(0).Mul(big.NewInt(55_000), big.NewInt(1_800_000_000))
	expectedFee := decimal.NewFromBigInt(feeWei, -18)
	if withdrawFee == nil || !withdrawFee.Equal(expectedFee) {
		t.Fatalf("withdraw fee mismatch: %v", withdrawFee)
	}
	if deleted != "eth-approve-fail" {
		t.Fatalf("msig delete mismatch: %s", deleted)
	}
	if companyRecord == nil {
		t.Fatalf("expected company fee record")
	}
	if companyRecord.TxType != "withdraw_approve_failed" {
		t.Fatalf("unexpected tx type: %s", companyRecord.TxType)
	}
	if !companyRecord.TxFee.Equal(expectedFee) {
		t.Fatalf("company record tx fee mismatch: %s", companyRecord.TxFee.String())
	}
	if !companyDelta.Equal(decimal.Zero) {
		t.Fatalf("company fee delta should be zero, got %s", companyDelta.String())
	}
	if !feeDelta.Equal(expectedFee) {
		t.Fatalf("fee delta mismatch: %s", feeDelta.String())
	}
}
