package models

import (
	"database/sql"
	"time"
)

// type SyncerTask struct {
// 	Id          uint64                 `json:"id" db:"syncer_task_id"`
// 	TxUuid      string                 `json:"tx_uuid" db:"tx_uuid"`
// 	TxType      uint8                  `json:"tx_type" db:"tx_type"`
// 	TxMessage   string                 `json:"tx_message" db:"tx_message"`
// 	TaskStatus  uint8                  `json:"task_status" db:"task_status"`
// 	TxVariables map[string]interface{} `json:"tx_variables" db:"tx_variables"`
// 	TxNetwork   string                 `json:"tx_network" db:"tx_network"`
// 	TxCurrency  string                 `json:"tx_currency" db:"tx_currency"`
// }

type SyncerTask struct {
	Id         uint64 `json:"id"            db:"syncer_task_id"`
	TxUuid     string `json:"tx_uuid"       db:"tx_uuid"`
	TxType     uint8  `json:"tx_type"       db:"tx_type"`
	TaskStatus int    `json:"task_status"   db:"task_status"`

	// 네트워크/자산
	TxNetwork  string `json:"tx_network"    db:"tx_network"`
	TxCurrency string `json:"tx_currency"   db:"tx_currency"`

	// 온체인 전송 결과(없을 수 있음)
	TxMessage sql.NullString `json:"tx_message"    db:"tx_message"`
	RawTxHex  sql.NullString `json:"raw_tx_hex"    db:"raw_tx_hex"`

	// 예약/리스/재시도
	NextRunAt      sql.NullTime   `json:"next_run_at"      db:"reg_date"`         // 예약 시간
	LeaseExpiresAt sql.NullTime   `json:"lease_expires_at" db:"lease_expires_at"` // 리스 만료
	ExecToken      sql.NullString `json:"exec_token"       db:"exec_token"`       // 워커-토큰
	LockedBy       sql.NullString `json:"locked_by"        db:"locked_by"`        // 잡고있는 워커 ID
	RetryCount     int            `json:"retry_count"      db:"retry_count"`
	Version        int            `json:"version"          db:"version"`

	// 시간
	CreatedAt time.Time `json:"created_at"      db:"created_at"`
	UpdatedAt time.Time `json:"updated_at"      db:"updated_at"`

	// 페이로드(JSON 문자열 컬럼을 코드에서 map으로 디코드해 사용)
	TxVariables map[string]interface{} `json:"tx_variables" db:"-"`
	TaskPayload sql.NullString         `json:"task_payload" db:"task_payload"`
	TaskType    TaskType               `json:"task_type"    db:"-"`

	// 보내는 주소(주소별 직렬화 Gate용)
	TxFrom sql.NullString `json:"tx_from" db:"tx_from"`

	// 적용 완료 시각
	AppliedAt sql.NullTime `json:"applied_at" db:"applied_at"`

	// 선택: 운영 가시성
	LastError   sql.NullString `json:"last_error" db:"last_error"`
	LastTriedAt sql.NullTime   `json:"last_tried_at" db:"last_tried_at"`
}
