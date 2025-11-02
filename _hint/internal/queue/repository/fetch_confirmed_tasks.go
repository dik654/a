package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
	"fmt"
	"log"
)

func FetchConfirmedTasks(ctx context.Context, confirmChan chan models.ExtendedSyncerTask) {
	// 프로그램 재시작했을 때 tx watcher가 confirmed된 트랜잭션을 바탕으로 db 작업을 할 수 있도록 다시 전달하는 부분
	query := fmt.Sprintf(`
		SELECT tx_type, tx_uuid, tx_message, tx_variables, tx_network, tx_currency, receipt_block, confirmation_block
		FROM %s.syncer_task
		WHERE task_status = ?
		ORDER BY syncer_task_id ASC
	`, types.DB_NAME)

	rows, err := types.DB.QueryContext(ctx, query, models.StatusWatching)
	if err != nil {
		types.Log.Fatalf("fail to fetch pending tasks: %v", err)
	}
	defer rows.Close()

	// 결과를 미리 메모리로 로드
	var tasks []models.ExtendedSyncerTask
	for rows.Next() {
		var task models.ExtendedSyncerTask
		var txVariables string
		var receiptBlock sql.NullInt64
		var confirmationBlock sql.NullInt64

		if err := rows.Scan(&task.TxType, &task.TxUuid, &task.TxMessage, &txVariables, &task.TxNetwork, &task.TxCurrency, &receiptBlock, &confirmationBlock); err != nil {
			types.Log.Errorf("failed to read pending tasks: %v", err)
			continue
		}

		// JSON 문자열 -> map 변환
		err = json.Unmarshal([]byte(txVariables), &task.TxVariables)
		if err != nil {
			log.Fatalf("fail to decoding json to map: %v", err)
		}

		if receiptBlock.Valid {
			task.ReceiptBlock = uint64Ptr(uint64(receiptBlock.Int64))
		}
		if confirmationBlock.Valid {
			task.ConfirmationBlock = uint64Ptr(uint64(confirmationBlock.Int64))
		}

		tasks = append(tasks, task)
	}

	// rows 닫기 (DB 리소스 해제)
	rows.Close()

	// 작업을 채널에 전달
	for _, task := range tasks {
		confirmChan <- task
	}
}
