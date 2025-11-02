package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/types"
	"fmt"
)

func DeleteTaskFromDB(ctx context.Context, tx *sql.Tx, txHash string) error {
	query := fmt.Sprintf(`DELETE FROM %s.syncer_task WHERE tx_message = ?`, types.DB_NAME)
	_, err := tx.ExecContext(ctx, query, txHash)
	if err != nil {
		return fmt.Errorf("db deletion failed for tx message %s: %v", txHash, err)
	}
	return nil
}
