package queue

// import (
// 	"bytes"
// 	"fmt"
// 	"sync"

// 	"fm-go-rpc/internal/chains/filecoin/view"
// 	queue_models "fm-go-rpc/internal/queue/models"
// 	"fm-go-rpc/types"
// 	lotustypes "fm-go-rpc/types/lotus"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// type TxHandler func(receipt *lotustypes.MessageReceipt, proposeReturn *multisig.ProposeReturn, approveReturn *multisig.ApproveReturn, ethReturnBytes []byte, task queue_models.SyncerTask)

// type TxHandlerSet struct {
// 	OnSuccess TxHandler
// 	OnFailure TxHandler
// }

// func TaskWorker(taskChan <-chan queue_models.SyncerTask, wg *sync.WaitGroup, workerID int) {
// 	defer wg.Done()

// 	for task := range taskChan {
// 		// 트랜잭션 완료 여부 확인
// 		types.JsonLog.Printf("StateWaitMsg 시작: %s", task.TxMessage)
// 		receipt, err := view.CheckMessageStatus(task.TxMessage)
// 		if err != nil {
// 			types.JsonLog.Errorf("메시지 상태 확인 오류: %v\n", err)
// 			continue
// 		}
// 		types.JsonLog.Printf("StateWaitMsg 종료: %s", task.TxMessage)

// 		// DB 업데이트
// 		dbTxProcess(workerID, receipt, task)
// 	}
// }

// func dbTxProcess(workerID int, receipt lotustypes.MessageReceipt, task queue_models.SyncerTask) {
// 	txHandlers := map[queue_models.TxType]TxHandlerSet{
// 		// LpPoolApproveWithdraw: {
// 		// 	OnSuccess: queue_application.LpApproveWithdrawSuccess,
// 		// 	OnFailure: queue_application.LpApproveWithdrawFailure,
// 		// },
// 		// BpPoolApproveBorrow: {
// 		// 	OnSuccess: queue_application.BpApproveBorrowSuccess,
// 		// 	OnFailure: queue_application.BpApproveBorrowFailure,
// 		// },
// 		// LpPoolDeposit: {
// 		// 	OnSuccess: queue_application.LpDepositSuccess,
// 		// 	OnFailure: queue_application.LpDepositFailure,
// 		// },
// 		// LpPoolProposeWithdraw: {
// 		// 	OnSuccess: queue_application.LpProposeWithdrawSuccess,
// 		// 	OnFailure: queue_application.LpProposeWithdrawFailure,
// 		// },
// 		// BpPoolProposeBorrow: {
// 		// 	OnSuccess: queue_application.BpProposeBorrowSuccess,
// 		// 	OnFailure: queue_application.BpProposeBorrowFailure,
// 		// },
// 		// BpPoolPayInterest: {
// 		// 	OnSuccess: queue_application.BpPayInterestSuccess,
// 		// 	OnFailure: queue_application.BpPayInterestFailure,
// 		// },
// 		// BpPoolPayBorrowed: {
// 		// 	OnSuccess: queue_application.BpPayBorrowedSuccess,
// 		// 	OnFailure: queue_application.BpPayBorrowedFailure,
// 		// },
// 		// CentralPoolPayInterest: {
// 		// 	OnSuccess: queue_application.CentralPayInterestSuccess,
// 		// 	OnFailure: queue_application.CentralPayInterestFailure,
// 		// },
// 	}

// 	txType := queue_models.TxType(task.TxType)
// 	switch txType {
// 	case queue_models.LpPoolProposeWithdraw, queue_models.BpPoolProposeBorrow:
// 		proposeTxProcess(workerID, receipt, task, txHandlers[txType])
// 	case queue_models.LpPoolApproveWithdraw, queue_models.BpPoolApproveBorrow:
// 		approveTxProcess(workerID, receipt, task, txHandlers[txType])
// 	case queue_models.LpPoolDeposit, queue_models.BpPoolPayInterest, queue_models.BpPoolPayBorrowed:
// 		generalTxProcess(workerID, receipt, task, txHandlers[txType])
// 	default:
// 		return
// 	}
// }

// func proposeTxProcess(workerID int, receipt lotustypes.MessageReceipt, task queue_models.SyncerTask, txHandler TxHandlerSet) {
// 	var proposeReturn multisig.ProposeReturn

// 	err := proposeReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to decoding CBOR: %v", err)
// 		return
// 	}

// 	if receipt.ExitCode == 0 {
// 		txHandler.OnSuccess(&receipt, &proposeReturn, nil, nil, task)
// 		// 작업 완료 후 DB에서 작업 삭제
// 		// TODO: db tx로 처리
// 		query := fmt.Sprintf(`
// 			DELETE FROM %s.syncer_task WHERE tx_message = ?
// 		`, types.DB_NAME)
// 		_, err = types.DB.Exec(query, task.TxMessage)
// 		if err != nil {
// 			types.Log.Errorf("Worker %d: delete task failed - tx message: %s, Error: %v", workerID, task.TxMessage, err)
// 			return
// 		}
// 	} else {
// 		txHandler.OnFailure(&receipt, &proposeReturn, nil, nil, task)
// 	}
// }

// func approveTxProcess(workerID int, receipt lotustypes.MessageReceipt, task queue_models.SyncerTask, txHandler TxHandlerSet) {
// 	var approveReturn multisig.ApproveReturn

// 	err := approveReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
// 	if err != nil {
// 		types.JsonLog.Errorf("approve return decoding error: %v\n", err)
// 		return
// 	}
// 	ethReturnBytes, err := view.LotusDecodingCbor(approveReturn.Ret)
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to decoding cbor: %v", err)
// 		return
// 	}

// 	if approveReturn.Applied && approveReturn.Code == 0 {
// 		txHandler.OnSuccess(&receipt, nil, &approveReturn, ethReturnBytes, task)
// 		// 작업 완료 후 DB에서 작업 삭제
// 		query := fmt.Sprintf(`
// 			DELETE FROM %s.syncer_task WHERE tx_message = ?
// 		`, types.DB_NAME)
// 		_, err = types.DB.Exec(query, task.TxMessage)
// 		if err != nil {
// 			types.Log.Errorf("Worker %d: delete task failed - tx message: %s, Error: %v", workerID, task.TxMessage, err)
// 			return
// 		}
// 	} else {
// 		txHandler.OnFailure(&receipt, nil, &approveReturn, ethReturnBytes, task)
// 	}
// }

// func generalTxProcess(workerID int, receipt lotustypes.MessageReceipt, task queue_models.SyncerTask, txHandler TxHandlerSet) {
// 	var ethReturnBytes []byte
// 	if receipt.Return != nil {
// 		localEthReturnBytes, err := view.LotusDecodingCbor(receipt.Return)
// 		if err != nil {
// 			types.JsonLog.Errorf("fail to decoding cbor: %v", err)
// 			return
// 		}
// 		ethReturnBytes = localEthReturnBytes
// 	}
// 	if receipt.ExitCode == 0 {
// 		txHandler.OnSuccess(&receipt, nil, nil, ethReturnBytes, task)
// 		// 작업 완료 후 DB에서 작업 삭제
// 		query := fmt.Sprintf(`
// 			DELETE FROM %s.syncer_task WHERE tx_message = ?
// 		`, types.DB_NAME)
// 		_, err := types.DB.Exec(query, task.TxMessage)
// 		if err != nil {
// 			types.Log.Errorf("Worker %d: delete task failed - tx message: %s, Error: %v", workerID, task.TxMessage, err)
// 			return
// 		}
// 	} else {
// 		txHandler.OnFailure(&receipt, nil, nil, ethReturnBytes, task)
// 	}
// }
