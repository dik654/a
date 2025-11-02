package repository

// import (
// 	"fmt"

// 	"fm-go-rpc/types"
// )

// func InsertSyncerTask(txType uint8, txUuid string, txMessage string, txVariables string) error {
// 	// INSERT syncer_task
// 	syncerTaskInsertQuery := fmt.Sprintf(`
// 		INSERT INTO %s.syncer_task (tx_type, tx_uuid, tx_message, tx_variables)
// 		VALUES (?, ?, ?, ?)`, types.LEDGER_DB_NAME)
// 	_, err := types.DB.Exec(syncerTaskInsertQuery, txType, txUuid, txMessage, txVariables)
// 	if err != nil {
// 		return fmt.Errorf("syncer_task INSERT 실패: %v", err)
// 	}

// 	return nil
// }
