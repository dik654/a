package repository

import (
	"context"
	"encoding/json"
	"fm-go-rpc/types"
	"fmt"
	"strconv"
)

func GetFailedTasks(ctx context.Context, limitStr, offsetStr string) ([]map[string]interface{}, error) {
	// string → int 변환
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		return nil, fmt.Errorf("invalid limit: %v", err)
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		return nil, fmt.Errorf("invalid offset: %v", err)
	}

	query := `
		SELECT id, created_at, tx_uuid, tx_network, tx_currency, tx_type, tx_message, tx_variables, reason
		FROM syncer_failed_task
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`

	rows, err := types.DB.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query failed tasks: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}

	for rows.Next() {
		var (
			id         uint64
			createdAt  string
			txUuid     string
			txNetwork  string
			txCurrency string
			txType     uint8
			txMessage  string
			txVarsJSON []byte
			reason     string
		)

		if err := rows.Scan(&id, &createdAt, &txUuid, &txNetwork, &txCurrency, &txType, &txMessage, &txVarsJSON, &reason); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}

		var txVars map[string]interface{}
		if err := json.Unmarshal(txVarsJSON, &txVars); err != nil {
			txVars = map[string]interface{}{"parse_error": string(txVarsJSON)}
		}

		results = append(results, map[string]interface{}{
			"id":           id,
			"created_at":   createdAt,
			"tx_network":   txNetwork,
			"tx_currency":  txCurrency,
			"tx_uuid":      txUuid,
			"tx_type":      txType,
			"tx_message":   txMessage,
			"tx_variables": txVars,
			"reason":       reason,
		})
	}

	return results, nil
}
