package processor

// import (
// 	"encoding/hex"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/types"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func CentralPayInterestFailure(receipt *types.MessageReceipt, proposeReturn *multisig.ProposeReturn, approveReturn *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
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
// 	repaymentTxId := uint64(txIdFloat)

// 	ethReturnString := hex.EncodeToString(ethReturnBytes)

// 	repaymentType := "repayment_failed:" + receipt.ExitCode.String()
// 	// bp_repayment_tx UPDATE
// 	updateRepaymentTx := &models.RepaymentTx{
// 		RepaymentTxID: repaymentTxId,
// 		TxMessage:     &task.TxMessage,
// 		RepaymentType: &repaymentType,
// 		Memo:          &ethReturnString,
// 	}
// 	query.UpdateRepaymentTxDetails(nil, updateRepaymentTx)
// }
