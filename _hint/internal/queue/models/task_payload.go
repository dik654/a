package models

type TaskType uint8

const (
	TaskPoolDeposit TaskType = iota + 1
	TaskPoolProposeWithdraw
	TaskPoolApprove
	TaskPoolReject
)

// 큐에 저장할 공통 payload (유니온)
type TaskPayload struct {
	// 공통 메타
	Op       TaskType `json:"op"`
	Network  string   `json:"network"`
	Currency string   `json:"currency"`

	// Deposit 전용
	UserUuid string `json:"userUuid,omitempty"`
	Amount   string `json:"amount,omitempty"` // 10^decimals 반영 문자열
	// Propose 전용
	ToAddress string `json:"toAddress,omitempty"`
	// Approve/Reject 전용
	TxID string `json:"txId,omitempty"`

	// 선택: 부가 정보
	TradePrice string `json:"tradePrice,omitempty"`
}
