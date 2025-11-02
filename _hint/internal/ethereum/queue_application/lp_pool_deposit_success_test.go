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

func TestLpPoolDepositSuccess_GasFeeConversion(t *testing.T) {
	origGetSupportedAsset := getSupportedAsset
	origUpdateTx := updateTransactionRecordByTxUuid
	origUpdateDeposit := updateDepositTransactionRecordByTxUuid
	origGetDeposit := getDepositTransactionByTxUuid
	origIncrementUser := incrementUserDepositFields
	origIncrementTotal := incrementTotalDepositInfoFields
	origInsertVesting := insertDepositVestingQueue
	origInsertCompany := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance

	defer func() {
		getSupportedAsset = origGetSupportedAsset
		updateTransactionRecordByTxUuid = origUpdateTx
		updateDepositTransactionRecordByTxUuid = origUpdateDeposit
		getDepositTransactionByTxUuid = origGetDeposit
		incrementUserDepositFields = origIncrementUser
		incrementTotalDepositInfoFields = origIncrementTotal
		insertDepositVestingQueue = origInsertVesting
		insertCompanyFeeRecord = origInsertCompany
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	getSupportedAsset = func(ctx context.Context, network, currency string) (*web_facade_models.SupportedAsset, error) {
		return &web_facade_models.SupportedAsset{Decimals: 18}, nil
	}

	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, status, reason string) error {
		return nil
	}

	var depositFee *decimal.Decimal
	updateDepositTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, confirmedAt time.Time, confirmedTxHash, confirmedReason string, additionalFee *decimal.Decimal) error {
		depositFee = additionalFee
		return nil
	}

	depositRecord := &web_facade_models.DepositTransactionRecord{
		ExecutedAmount: decimal.RequireFromString("3"),
		CompanyFee:     decimal.RequireFromString("0.05"),
	}

	getDepositTransactionByTxUuid = func(ctx context.Context, network, currency, txUUID string) (*web_facade_models.DepositTransactionRecord, string, error) {
		return depositRecord, "dep-user", nil
	}

	incrementUserDepositFields = func(ctx context.Context, tx *sql.Tx, userUUID, network, currency string, fields map[string]decimal.Decimal) error {
		if v := fields["user_total_deposit"]; !v.Equal(decimal.RequireFromString("3")) {
			t.Fatalf("user deposit delta mismatch: %s", v.String())
		}
		return nil
	}

	incrementTotalDepositInfoFields = func(ctx context.Context, tx *sql.Tx, network, currency string, deltas map[string]decimal.Decimal, opts ...infos_repository.TotalIncOption) error {
		if v := deltas["total_deposit"]; !v.Equal(decimal.RequireFromString("3")) {
			t.Fatalf("total deposit delta mismatch: %s", v.String())
		}
		return nil
	}

	var vestingCreated bool
	insertDepositVestingQueue = func(ctx context.Context, tx *sql.Tx, record *web_facade_models.DepositVestingQueue) error {
		vestingCreated = true
		return nil
	}

	var companyFee decimal.Decimal
	var txFee decimal.Decimal
	insertCompanyFeeRecord = func(ctx context.Context, tx *sql.Tx, network, currency string, record *web_facade_models.CompanyFeeRecord) error {
		companyFee = record.CompanyFee
		txFee = record.TxFee
		return nil
	}

	incrementTotalCompanyBalance = func(ctx context.Context, tx *sql.Tx, network, currency string, companyFeeDelta, txFeeDelta decimal.Decimal) error {
		if !companyFeeDelta.Equal(decimal.RequireFromString("0.05")) {
			t.Fatalf("company fee delta mismatch: %s", companyFeeDelta.String())
		}
		expected := decimal.RequireFromString("0.000021")
		if !txFeeDelta.Equal(expected) {
			t.Fatalf("tx fee delta mismatch: %s", txFeeDelta.String())
		}
		return nil
	}

	receipt := &ethtypes.Receipt{
		GasUsed:           21000,
		EffectiveGasPrice: big.NewInt(1_000_000_000),
	}

	task := queue_models.SyncerTask{
		TxMessage: sql.NullString{String: "0xdeposithash", Valid: true},
		TxVariables: map[string]interface{}{
			"txUuid":   "dep-eth-uuid",
			"network":  "ETH",
			"currency": "DAI",
		},
	}

	if _, err := LpDepositSuccess(context.Background(), nil, receipt, task); err != nil {
		t.Fatalf("LpDepositSuccess returned error: %v", err)
	}

	if depositFee == nil || !depositFee.Equal(decimal.RequireFromString("0.000021")) {
		t.Fatalf("deposit fee mismatch: %+v", depositFee)
	}
	if !vestingCreated {
		t.Fatalf("expected vesting queue insertion")
	}
	if !companyFee.Equal(decimal.RequireFromString("0.05")) || !txFee.Equal(decimal.RequireFromString("0.000021")) {
		t.Fatalf("company fee/tx fee mismatch: %s / %s", companyFee.String(), txFee.String())
	}
}
