package repository

import (
	"context"
	"database/sql"
	"fmt"

	"fm-go-rpc/internal/queue/models"
	"fm-go-rpc/types"
)

func SetTxSent(ctx context.Context, tx *sql.Tx, txUUID, txHash string, rawHex *string) error {
	q := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET tx_message = ?, 
		    %s,
		    updated_at = NOW()
		WHERE tx_uuid = ?`,
		types.DB_NAME,
		// rawTxHex 컬럼이 있다면
		"raw_tx_hex = IFNULL(?, raw_tx_hex)",
	)

	if rawHex != nil {
		_, err := tx.ExecContext(ctx, q, txHash, *rawHex, txUUID)
		return err
	}
	// rawHex 없이
	q = fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET tx_message = ?,
		    updated_at = NOW()
		WHERE tx_uuid = ?`, types.DB_NAME)
	_, err := tx.ExecContext(ctx, q, txHash, txUUID)
	return err
}

func UpdateTaskBlocks(ctx context.Context, tx *sql.Tx, txUUID string, included, confirm uint64) error {
	q := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET included_block = ?, confirmation_block = ?, updated_at = NOW()
		WHERE tx_uuid = ?`, types.DB_NAME)
	_, err := tx.ExecContext(ctx, q, included, confirm, txUUID)
	return err
}

func UpdateTaskStatus(ctx context.Context, tx *sql.Tx, txUUID string, status int) error {
	q := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?, updated_at = NOW()
		WHERE tx_uuid = ?`, types.DB_NAME)
	_, err := tx.ExecContext(ctx, q, status, txUUID)
	return err
}

func RequeueTaskWithDelay(ctx context.Context, tx *sql.Tx, txUUID string, delaySec int) error {
	q := fmt.Sprintf(`
		UPDATE %s.syncer_task
		SET task_status = ?,
		    reg_date    = DATE_ADD(NOW(), INTERVAL ? SECOND),
		    updated_at  = NOW()
		WHERE tx_uuid = ?`, types.DB_NAME)
	_, err := tx.ExecContext(ctx, q, models.StatusReady, delaySec, txUUID)
	return err
}

func DeleteTaskByUUID(ctx context.Context, tx *sql.Tx, txUUID string) error {
	q := fmt.Sprintf(`DELETE FROM %s.syncer_task WHERE tx_uuid = ?`, types.DB_NAME)
	_, err := tx.ExecContext(ctx, q, txUUID)
	return err
}
