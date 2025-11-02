package queue_application

import (
	"fm-go-rpc/internal/chains/ethereum/blockchain"
	company_fee_records_repository "fm-go-rpc/internal/web_facade/repository/company_fee_records"
	deposit_vesting_queue_repository "fm-go-rpc/internal/web_facade/repository/deposit_vesting_queue"
	infos_repository "fm-go-rpc/internal/web_facade/repository/infos"
	msig_transaction_queue_repository "fm-go-rpc/internal/web_facade/repository/msig_transaction_queue"
	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	total_company_balance_info_repository "fm-go-rpc/internal/web_facade/repository/total_company_balance_info"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	user_deposit_info_repository "fm-go-rpc/internal/web_facade/repository/user_deposit_info"
)

var (
	getSupportedAsset = supported_asset_repository.GetSupportedAsset
	getRevertReason   = blockchain.GetRevertReason

	getWithdrawTransactionByTxUuid                 = transaction_records_repository.GetWithdrawTransactionByTxUuid
	updateTransactionRecordByTxUuid                = transaction_records_repository.UpdateTransactionRecordByTxUuid
	updateApproveWithdrawTransactionRecordByTxUuid = transaction_records_repository.UpdateApproveWithdrawTransactionRecordByTxUuid

	getMsigTransactionQueueByTxUuid    = msig_transaction_queue_repository.GetMsigTransactionQueueByTxUuid
	deleteMsigTransactionQueueByTxUuid = msig_transaction_queue_repository.DeleteMsigTransactionQueueByTxUuid

	incrementUserDepositFields      = user_deposit_info_repository.IncrementUserDepositFields
	incrementTotalDepositInfoFields = infos_repository.IncrementTotalDepositInfoFields

	insertCompanyFeeRecord       = company_fee_records_repository.InsertCompanyFeeRecord
	incrementTotalCompanyBalance = total_company_balance_info_repository.IncrementTotalCompanyBalance

	getDepositTransactionByTxUuid          = transaction_records_repository.GetDepositTransactionByTxUuid
	updateDepositTransactionRecordByTxUuid = transaction_records_repository.UpdateDepositTransactionRecordByTxUuid
	insertDepositVestingQueue              = deposit_vesting_queue_repository.InsertDepositVestingQueue
)
