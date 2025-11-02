package models

import queue_models "fm-go-rpc/internal/queue/models"

// EthTxHandlerSet은 성공 및 실패 핸들러를 묶는 구조체입니다.
type EthTxHandlerSet struct {
	OnSuccess TxHandler
	OnFailure TxHandler
}

type TxHandlers map[queue_models.TxType]EthTxHandlerSet
