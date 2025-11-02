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
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/shopspring/decimal"
)

func TestLpDepositSuccess_GasFeeConversion(t *testing.T) {
	origCheckStateReplay := checkStateReplay
	origUpdateTx := updateTransactionRecordByTxUuid
	origUpdateDeposit := updateDepositTransactionRecordByTxUuid
	origGetDeposit := getDepositTransactionByTxUuid
	origIncrementUser := incrementUserDepositFields
	origIncrementTotal := incrementTotalDepositInfoFields
	origInsertVesting := insertDepositVestingQueue
	origInsertCompany := insertCompanyFeeRecord
	origIncrementCompany := incrementTotalCompanyBalance

	defer func() {
		checkStateReplay = origCheckStateReplay
		updateTransactionRecordByTxUuid = origUpdateTx
		updateDepositTransactionRecordByTxUuid = origUpdateDeposit
		getDepositTransactionByTxUuid = origGetDeposit
		incrementUserDepositFields = origIncrementUser
		incrementTotalDepositInfoFields = origIncrementTotal
		insertDepositVestingQueue = origInsertVesting
		insertCompanyFeeRecord = origInsertCompany
		incrementTotalCompanyBalance = origIncrementCompany
	}()

	checkStateReplay = func(ctx context.Context, msgCid string) (*lotustypes.ReplayResult, error) {
		return &lotustypes.ReplayResult{
			GasCost: lotustypes.GasCost{TotalCost: "2000000000000000000"},
		}, nil
	}

	updateTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID, status, reason string) error {
		if status != "success_deposit" {
			t.Fatalf("unexpected status: %s", status)
		}
		return nil
	}

	var depositFee *decimal.Decimal
	updateDepositTransactionRecordByTxUuid = func(ctx context.Context, tx *sql.Tx, network, currency, txUUID string, confirmedAt time.Time, confirmedTxHash, confirmedReason string, additionalFee *decimal.Decimal) error {
		depositFee = additionalFee
		return nil
	}

	depositRecord := &web_facade_models.DepositTransactionRecord{
		ExecutedAmount: decimal.RequireFromString("5"),
		CompanyFee:     decimal.RequireFromString("0.2"),
	}

	getDepositTransactionByTxUuid = func(ctx context.Context, network, currency, txUUID string) (*web_facade_models.DepositTransactionRecord, string, error) {
		return depositRecord, "user-1", nil
	}

	incrementUserDepositFields = func(ctx context.Context, tx *sql.Tx, userUUID, network, currency string, fields map[string]decimal.Decimal) error {
		expected := decimal.RequireFromString("5")
		if v := fields["user_total_deposit"]; !v.Equal(expected) {
			t.Fatalf("user total deposit mismatch: %s", v.String())
		}
		return nil
	}

	incrementTotalDepositInfoFields = func(ctx context.Context, tx *sql.Tx, network, currency string, deltas map[string]decimal.Decimal, opts ...infos_repository.TotalIncOption) error {
		if v := deltas["total_deposit"]; !v.Equal(decimal.RequireFromString("5")) {
			t.Fatalf("total deposit delta mismatch: %s", v.String())
		}
		return nil
	}

	var vestingInserted bool
	insertDepositVestingQueue = func(ctx context.Context, tx *sql.Tx, record *web_facade_models.DepositVestingQueue) error {
		vestingInserted = true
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
		if !companyFeeDelta.Equal(decimal.RequireFromString("0.2")) {
			t.Fatalf("company fee delta mismatch: %s", companyFeeDelta.String())
		}
		expectedTxFeeDelta := decimal.RequireFromString("2")
		if !txFeeDelta.Equal(expectedTxFeeDelta) {
			t.Fatalf("tx fee delta mismatch: %s", txFeeDelta.String())
		}
		return nil
	}

	task := queue_models.SyncerTask{
		TxVariables: map[string]interface{}{
			"txUuid":   "dep-uuid",
			"network":  "FIL",
			"currency": "FIL",
		},
		TxMessage: sql.NullString{String: "bafy...deposit", Valid: true},
	}

	_, err := LpDepositSuccess(context.Background(), nil, &lotustypes.MessageReceipt{}, nil, nil, nil, task)
	if err != nil {
		t.Fatalf("LpDepositSuccess returned error: %v", err)
	}

	if depositFee == nil || !depositFee.Equal(decimal.RequireFromString("2")) {
		t.Fatalf("expected deposit fee to equal 2, got %+v", depositFee)
	}
	if !vestingInserted {
		t.Fatalf("expected vesting record to be inserted")
	}
	gasInt, _ := big.NewInt(0).SetString("2000000000000000000", 10)
	expectedCompanyTxFee := decimal.NewFromBigInt(gasInt, 18)
	if !companyFee.Equal(decimal.RequireFromString("0.2")) || !txFee.Equal(expectedCompanyTxFee) {
		t.Fatalf("company fee/tx fee mismatch: %s / %s", companyFee.String(), txFee.String())
	}
}
