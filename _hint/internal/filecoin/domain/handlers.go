package domain

import (
	filecoin_models "fm-go-rpc/internal/chains/filecoin/models"
	queue_application "fm-go-rpc/internal/chains/filecoin/queue_application"
	queue_models "fm-go-rpc/internal/queue/models"
)

func NewHandlerRegistry() HandlerRegistry {
	return HandlerRegistry{
		queue_models.LpPoolApproveWithdraw: {
			op: opApprove,
			handlers: filecoin_models.FilTxHandlerSet{
				OnSuccess: queue_application.LpApproveWithdrawSuccess,
				OnFailure: queue_application.LpApproveWithdrawFailure,
			},
		},
		queue_models.LpPoolDeposit: {
			op: opGeneral,
			handlers: filecoin_models.FilTxHandlerSet{
				OnSuccess: queue_application.LpDepositSuccess,
				OnFailure: queue_application.LpDepositFailure,
			},
		},
		queue_models.LpPoolProposeWithdraw: {
			op: opPropose,
			handlers: filecoin_models.FilTxHandlerSet{
				OnSuccess: queue_application.LpProposeWithdrawSuccess,
				OnFailure: queue_application.LpProposeWithdrawFailure,
			},
		},
		queue_models.LpPoolRejectWithdraw: {
			op: opReject,
			handlers: filecoin_models.FilTxHandlerSet{
				OnSuccess: queue_application.LpRejectWithdrawSuccess,
				OnFailure: queue_application.LpRejectWithdrawFailure,
			},
		},
	}
}
