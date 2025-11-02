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

func TestLpDepositFailure_GasFeeScaling(t *testing.T) {
	origGetRevert := getRevertReason
	origUpdateTx := updateTransactionRecordByTxUuid
	origGetAsset := getSupportedAsset
	origUpdateDeposit := updateDepositTransactionRecordByTxUuid
	origInsertCompany := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance

	defer func() {
		getRevertReason = origGetRevert
		updateTransactionRecordByTxUuid = origUpdateTx
		getSupportedAsset = origGetAsset
		updateDepositTransactionRecordByTxUuid = origUpdateDeposit
		insertCompanyFeeRecord = origInsertCompany
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	getRevertReason = func(ctx context.Context, hash common.Hash) (string, error) {
		return "execution reverted: fail", nil
	}

	getSupportedAsset = func(ctx context.Context, network, currency string) (*web_facade_models.SupportedAsset, error) {
		return &web_facade_models.SupportedAsset{Decimals: 6}, nil
	}

	var capturedStatus, capturedReason string
	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, status, reason string) error {
		capturedStatus = status
		capturedReason = reason
		return nil
	}

	var depositFee *decimal.Decimal
	updateDepositTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, confirmedAt time.Time, txHash, result string, fee *decimal.Decimal) error {
		depositFee = fee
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

	receipt := &ethtypes.Receipt{
		GasUsed:           42_000,
		EffectiveGasPrice: big.NewInt(2_500_000_000), // 2.5 gwei
	}

	task := queue_models.SyncerTask{
		TxVariables: map[string]interface{}{
			"txUuid":   "eth-deposit-fail",
			"network":  "ETH",
			"currency": "USDC",
		},
		TxMessage: sql.NullString{String: "0xdeaddead", Valid: true},
	}

	if _, err := LpDepositFailure(context.Background(), nil, receipt, task); err != nil {
		t.Fatalf("LpDepositFailure returned error: %v", err)
	}

	if capturedStatus != "failed_deposit" {
		t.Fatalf("unexpected status: %s", capturedStatus)
	}
	if capturedReason != "execution reverted: fail" {
		t.Fatalf("reason mismatch: %s", capturedReason)
	}

	feeWei := big.NewInt(0).Mul(big.NewInt(42000), big.NewInt(2_500_000_000))
	expectedFee := decimal.NewFromBigInt(feeWei, -6)
	if depositFee == nil || !depositFee.Equal(expectedFee) {
		t.Fatalf("deposit fee mismatch: %v", depositFee)
	}
	if companyRecord == nil {
		t.Fatalf("expected company fee record")
	}
	if companyRecord.TxType != "deposit_approve_failed" {
		t.Fatalf("unexpected tx type: %s", companyRecord.TxType)
	}
	if !companyRecord.TxFee.Equal(expectedFee) {
		t.Fatalf("company record tx fee mismatch: %s", companyRecord.TxFee.String())
	}
	if !companyDelta.Equal(decimal.Zero) {
		t.Fatalf("company fee delta should be zero, got %s", companyDelta.String())
	}
	if !txFeeDelta.Equal(expectedFee) {
		t.Fatalf("tx fee delta mismatch: %s", txFeeDelta.String())
	}
}
