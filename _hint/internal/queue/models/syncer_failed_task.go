package models

// CREATE TABLE syncer_failed_task (
//     id            BIGINT AUTO_INCREMENT PRIMARY KEY,
//     tx_uuid       VARCHAR(64) NOT NULL,
//     tx_type       TINYINT NOT NULL,
//     tx_message    VARCHAR(66) NOT NULL,
//     tx_variables  JSON,
//     reason        TEXT,
//     created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
// );

type SyncerFailedTask struct {
	ID          uint64                 `db:"id"`
	TxUuid      string                 `db:"tx_uuid"`
	TxNetwork   string                 `db:"tx_network"`
	TxCurrency  string                 `db:"tx_currency"`
	TxType      uint8                  `db:"tx_type"`
	TxMessage   string                 `db:"tx_message"`
	TxVariables map[string]interface{} `db:"tx_variables"`
	Reason      string                 `db:"reason"`
	CreatedAt   string                 `db:"created_at"`
}
