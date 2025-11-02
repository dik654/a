package repository

import "database/sql"

func DeleteMsigTransactionQueueByTxUUID(
	tx *sql.Tx,
	txUUID string,
) error {
	sql := `DELETE FROM msig_transaction_queue WHERE tx_uuid = ?`
	_, err := tx.Exec(sql, txUUID)
	return err
}
