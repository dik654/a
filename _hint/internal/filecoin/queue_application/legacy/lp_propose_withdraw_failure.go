package processor

// import (
// 	"encoding/hex"
// 	"strconv"

// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// 	"fm-go-rpc/types"
// 	lotustypes "fm-go-rpc/types/lotus"

// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// func LpProposeWithdrawFailure(receipt *lotustypes.MessageReceipt, _ *multisig.ProposeReturn, _ *multisig.ApproveReturn, ethReturnBytes []byte, task models.SyncerTask) {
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

// 	ethReturnString := hex.EncodeToString(ethReturnBytes)
// 	approveStatus := "propose_failed:" + receipt.ExitCode.Error()
// 	updateLiquidityTx := &models.LiquidityTx{
// 		LiquidID:      liquidId,
// 		ApproveStatus: &approveStatus,
// 		Memo:          &ethReturnString,
// 	}
// 	err = query.UpdateLiquidityTxDetails(nil, updateLiquidityTx)
// 	if err != nil {
// 		types.Log.Errorf("error to update propose withdraw fail db liquidity tx: %v", err)
// 	}
// }
