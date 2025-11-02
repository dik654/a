package repository

import (
	"context"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/types"
	"fmt"
	"strconv"
)

func GetTransactionRecordsByUserUuid(
	ctx context.Context,
	network, currency, userUuid string,
	limitStr, offsetStr string,
) ([]*models.TransactionRecord, error) {
	// string → int 변환
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		return nil, fmt.Errorf("invalid limit: %v", err)
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		return nil, fmt.Errorf("invalid offset: %v", err)
	}

	transactionTable := repository.BuildTableName(network, currency, "transaction_records")

	query := fmt.Sprintf(`
		SELECT tx_uuid, created_at, type, status, tx_hash, amount, reason
		FROM %s
		WHERE user_uuid = ?
		ORDER BY id DESC
		LIMIT ? OFFSET ?
	`, transactionTable)

	rows, err := types.DB.QueryContext(ctx, query, userUuid, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query transaction_records failed: %w", err)
	}
	defer rows.Close()

	var records []*models.TransactionRecord

	for rows.Next() {
		var rec models.TransactionRecord
		err := rows.Scan(
			&rec.TxUUID,
			&rec.CreatedAt,
			&rec.Type,
			&rec.Status,
			&rec.TxHash,
			&rec.Amount,
			&rec.Reason,
		)
		if err != nil {
			return nil, fmt.Errorf("scan transaction_records failed: %w", err)
		}
		records = append(records, &rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return records, nil
}
