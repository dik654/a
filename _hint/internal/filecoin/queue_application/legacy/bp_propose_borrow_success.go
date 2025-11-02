package processor

// import (
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/types"
// 	"fm-go-rpc/utils"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// 	"github.com/sirupsen/logrus"
// )

// func BpProposeBorrowSuccess(_ *types.MessageReceipt, proposeReturn *multisig.ProposeReturn, _ *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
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

// 	approveStatus := "propose_accept"
// 	txId := fmt.Sprintf("%d", uint64(proposeReturn.TxnID))
// 	updateBorrowTx := &models.BorrowTx{
// 		BorrowID:      borrowId,
// 		ApproveStatus: &approveStatus,
// 		TxMessage:     &task.TxMessage,
// 		MSigID:        &txId,
// 	}
// 	err := query.UpdateBorrowTxDetails(nil, updateBorrowTx)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to update propose withdraw accept db liquidity tx: %v", err)
// 		return
// 	}

// 	message := fmt.Sprintf("DB withdraw tx table index: %d\n txCID: %s", borrowId, task.TxMessage)
// 	err = utils.SendSlackNotification("대출 1차 승인 실행완료", types.TX_SLACK_CHANNEL, message)
// 	if err != nil {
// 		logrus.WithFields(logrus.Fields{
// 			"error": err.Error(),
// 		}).Error("Failed to send Slack notification")
// 	}
// }
