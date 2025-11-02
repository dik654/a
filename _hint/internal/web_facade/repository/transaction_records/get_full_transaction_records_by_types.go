package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"

	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func GetFullTransactionsByTypes(
	ctx context.Context,
	network, currency, userUUID string,
	txTypes []string,
	limitStr, offsetStr string,
) ([]*models.FullTransaction, error) {
	if len(txTypes) == 0 {
		return nil, fmt.Errorf("txTypes cannot be empty")
	}

	limit, err := strconv.Atoi(strings.TrimSpace(limitStr))
	if err != nil || limit < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid limit")
	}
	offset, err := strconv.Atoi(strings.TrimSpace(offsetStr))
	if err != nil || offset < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid offset")
	}

	// ── 테이블명 (borrow/repay_* 제거) ───────────────────────────────
	transactionTable := repository.BuildTableName(network, currency, "transaction_records")
	depositTable := repository.BuildTableName(network, currency, "deposit_transaction_records")
	withdrawTable := repository.BuildTableName(network, currency, "withdraw_transaction_records")
	companyFeeTable := repository.BuildTableName(network, currency, "company_fee_records")

	// ── IN (...) 파라미터 ─────────────────────────────────────────
	placeholders := make([]string, len(txTypes))
	args := make([]interface{}, 0, len(txTypes)+3)
	for i, t := range txTypes {
		placeholders[i] = "?"
		args = append(args, t)
	}
	inClause := strings.Join(placeholders, ", ")

	// ── WHERE ─────────────────────────────────────────────────────
	whereClause := fmt.Sprintf("t.type IN (%s)", inClause)
	if userUUID != "" {
		whereClause += " AND t.user_uuid = ?"
		args = append(args, userUUID)
	}

	// ── COUNT ─────────────────────────────────────────────────────
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM %s t WHERE %s`, transactionTable, whereClause)
	var totalCount int64
	countArgs := make([]interface{}, len(txTypes))
	copy(countArgs, args[:len(txTypes)])
	if userUUID != "" {
		countArgs = append(countArgs, userUUID)
	}
	if err := types.DB.QueryRowContext(ctx, countQuery, countArgs...).Scan(&totalCount); err != nil {
		return nil, fmt.Errorf("count query failed: %w", err)
	}

	// LIMIT/OFFSET
	args = append(args, limit, offset)

	// ── 메인 쿼리 (borrow/repay_* 완전 제거) ─────────────────────────
	query := fmt.Sprintf(`
SELECT
    t.tx_uuid,
    t.user_uuid,
    t.created_at,
    dep.transfer_id,
    t.type,
    t.status,
    COALESCE(dep.from_address, w.from_address, '') AS from_address,
    COALESCE(dep.to_address,   w.to_address,   '') AS to_address,
    COALESCE(dep.requested_amount, w.requested_amount, 0) AS requested_amount,
    COALESCE(dep.executed_amount,  w.executed_amount,  0) AS executed_amount,
    NULL AS borrow_buffer,                        -- (삭제된 테이블 대체)
    fee.company_fee,
    fee.tx_fee,
    w.proposed_at,
    w.proposed_tx_hash,
    w.proposed_tx_reason,
    COALESCE(dep.confirmed_at, w.confirmed_at, t.created_at) AS confirmed_at,
    COALESCE(dep.confirmed_tx_hash, w.confirmed_tx_hash, '') AS confirmed_tx_hash,
    COALESCE(dep.confirmed_tx_reason, w.confirmed_tx_reason, '') AS confirmed_tx_reason,
    w.high_value_reason,
    t.reason,
    COALESCE(dep.trade_price, w.trade_price, NULL) AS trade_price
FROM %s t
LEFT JOIN %s dep ON t.tx_uuid = dep.tx_uuid
LEFT JOIN %s w   ON t.tx_uuid = w.tx_uuid
LEFT JOIN %s fee ON t.tx_uuid = fee.tx_uuid
WHERE %s
ORDER BY t.id DESC
LIMIT ? OFFSET ?`,
		transactionTable,
		depositTable,
		withdrawTable,
		companyFeeTable,
		whereClause,
	)

	rows, err := types.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query full transactions failed: %w", err)
	}
	defer rows.Close()

	var result []*models.FullTransaction
	for rows.Next() {
		var tx models.FullTransaction

		var (
			requestedAmount, executedAmount             sql.NullFloat64
			borrowBuffer, companyFee, txFee             sql.NullFloat64
			tradePrice                                  sql.NullFloat64
			createdAt, proposedAt, confirmedAt          sql.NullTime
			transferID, fromAddress                     sql.NullString
			toAddress, proposedTxHash, proposedTxReason sql.NullString
			confirmedTxHash                             sql.NullString
			confirmedTxReason, highValueReason          sql.NullString
		)

		if err := rows.Scan(
			&tx.TxUUID,
			&tx.UserUUID,
			&createdAt,
			&transferID,
			&tx.TxType,
			&tx.Status,
			&fromAddress,
			&toAddress,
			&requestedAmount,
			&executedAmount,
			&borrowBuffer, // NULL AS borrow_buffer 로 들어옴
			&companyFee,
			&txFee,
			&proposedAt, // withdraw에만 존재 → 없으면 NULL
			&proposedTxHash,
			&proposedTxReason,
			&confirmedAt,
			&confirmedTxHash,
			&confirmedTxReason,
			&highValueReason, // withdraw에만 존재 → 없으면 NULL
			&tx.Reason,
			&tradePrice,
		); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}

		// 매핑
		tx.CreatedAt = createdAt.Time
		tx.TransferID = transferID.String
		tx.FromAddress = fromAddress.String
		tx.ToAddress = toAddress.String

		if requestedAmount.Valid {
			tx.RequestedAmount = decimal.NewFromFloat(requestedAmount.Float64)
		}
		if executedAmount.Valid {
			tx.ExecutedAmount = decimal.NewFromFloat(executedAmount.Float64)
		}
		tx.BorrowBuffer = borrowBuffer
		tx.CompanyFee = companyFee
		tx.TxFee = txFee
		tx.ProposedAt = proposedAt
		tx.ProposedTxHash = proposedTxHash
		tx.ProposedTxReason = proposedTxReason
		tx.ConfirmedAt = confirmedAt.Time
		tx.ConfirmedTxHash = confirmedTxHash.String
		tx.ConfirmedTxReason = confirmedTxReason.String
		tx.HighValueReason = highValueReason
		tx.TradePrice = tradePrice

		result = append(result, &tx)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}
	return result, nil
}
