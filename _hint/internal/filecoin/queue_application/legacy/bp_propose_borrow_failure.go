package processor

// import (
// 	"encoding/hex"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/types"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func BpProposeBorrowFailure(receipt *types.MessageReceipt, _ *multisig.ProposeReturn, _ *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
// 	txIdValue, ok := task.TxVariables["txId"]
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get txId")
// 		return
// 	}

// 	// float64로 타입 단언
// 	txIdFloat, ok := txIdValue.(float64)
// 	if !ok {
// 		types.JsonLog.Errorf("txId is not a valid float64")
// 		return
// 	}

// 	// uint64로 변환
// 	borrowId := uint64(txIdFloat)

// 	ethReturnString := hex.EncodeToString(ethReturnBytes)
// 	approveStatus := "propose_failed:" + receipt.ExitCode.Error()
// 	updateBorrowTx := &models.BorrowTx{
// 		BorrowID:      borrowId,
// 		ApproveStatus: &approveStatus,
// 		TxMessage:     &task.TxMessage,
// 		Memo:          &ethReturnString,
// 	}
// 	err := query.UpdateBorrowTxDetails(nil, updateBorrowTx)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to update propose withdraw fail db liquidity tx: %v", err)
// 		return
// 	}
// }
