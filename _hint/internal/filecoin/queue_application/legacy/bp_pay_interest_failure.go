package processor

// import (
// 	"encoding/hex"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/types"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func BpPayInterestFailure(receipt *types.MessageReceipt, _ *multisig.ProposeReturn, _ *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
// 	txIdValue, ok := task.TxVariables["txId"]
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get txId")
// 		return
// 	}
// 	txIdFloat, ok := txIdValue.(float64)
// 	if !ok {
// 		types.JsonLog.Errorf("txId is not a valid float64")
// 		return
// 	}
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
