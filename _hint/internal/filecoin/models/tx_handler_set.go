package models

import queue_models "fm-go-rpc/internal/queue/models"

type FilTxHandlerSet struct {
	OnSuccess TxHandler
	OnFailure TxHandler
}

type TxHandlers map[queue_models.TxType]FilTxHandlerSet
