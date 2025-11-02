package processor

// import (
// 	"fmt"
// 	"strconv"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/types"
// 	"fm-go-rpc/utils"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// 	"github.com/sirupsen/logrus"
// )

// func LpProposeWithdrawSuccess(_ *types.MessageReceipt, proposeReturn *multisig.ProposeReturn, _ *multisig.ApproveReturn, _ []byte, task models.SyncerTask) {
// 	liquidIdStr, ok := task.TxVariables["txId"].(string)
// 	if !ok {
// 		types.JsonLog.Errorf("fail to get liquid id")
// 		return
// 	}
// 	liquidId, err := strconv.ParseUint(liquidIdStr, 10, 64) // 문자열을 32비트 정수로 변환
// 	if err != nil {
// 		types.JsonLog.Errorf("failed to parse liquid id string to int64: %v", err)
// 		return
// 	}

// 	approveStatus := "propose_accept"
// 	txId := fmt.Sprintf("%d", uint64(proposeReturn.TxnID))
// 	updateLiquidityTx := &models.LiquidityTx{
// 		LiquidID:      liquidId,
// 		ApproveStatus: &approveStatus,
// 		MSigID:        &txId,
// 	}
// 	err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
// 	if err != nil {
// 		types.Log.Errorf("error to update propose withdraw accept db liquidity tx: %v", err)
// 	}

// 	message := fmt.Sprintf("DB withdraw tx table index: %d\n txCID: %s", liquidId, task.TxMessage)
// 	err = utils.SendSlackNotification("출금 1차 승인 실행완료", types.TX_SLACK_CHANNEL, message)
// 	if err != nil {
// 		logrus.WithFields(logrus.Fields{
// 			"error": err.Error(),
// 		}).Error("Failed to send Slack notification")
// 	}
// }
