package domain

import (
	ethmodels "fm-go-rpc/internal/chains/ethereum/models"
	queue_application "fm-go-rpc/internal/chains/ethereum/queue_application"
	queue_models "fm-go-rpc/internal/queue/models"
)

func NewHandlerRegistry() HandlerRegistry {
	return HandlerRegistry{
		queue_models.LpPoolDeposit: {
			op: "deposit",
			handlers: ethmodels.EthTxHandlerSet{
				OnSuccess: queue_application.LpDepositSuccess,
				OnFailure: queue_application.LpDepositFailure,
			},
		},
		queue_models.LpPoolApproveWithdraw: {
			op: "approve",
			handlers: ethmodels.EthTxHandlerSet{
				OnSuccess: queue_application.LpApproveWithdrawSuccess,
				OnFailure: queue_application.LpApproveWithdrawFailure,
			},
		},
		queue_models.LpPoolProposeWithdraw: {
			op: "propose",
			handlers: ethmodels.EthTxHandlerSet{
				OnSuccess: queue_application.LpProposeWithdrawSuccess,
				OnFailure: queue_application.LpProposeWithdrawFailure,
			},
		},
		queue_models.LpPoolRejectWithdraw: {
			op: "reject",
			handlers: ethmodels.EthTxHandlerSet{
				OnSuccess: queue_application.LpRejectWithdrawSuccess,
				OnFailure: queue_application.LpRejectWithdrawFailure,
			},
		},
	}
}
