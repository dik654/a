package handler

// import (
// 	"context"
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	"fm-go-rpc/internal/filecoin/message"
// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"
// )

// func (s *FilecoinServer) MSigMainCancel(ctx context.Context, req *fmpb.MSigMainCancelRequest) (*fmpb.MSigMainCancelResponse, error) {
// 	msg, msgCID, err := message.MSigMainCancel(uint8(req.MsigType), req.TxId)
// 	if err != nil {
// 		return &fmpb.MSigMainCancelResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := kms.SignMessageFilecoin(2, types.MAIN_AWS_KEY_ID, msg, msgCID)
// 	if err != nil {
// 		return &fmpb.MSigMainCancelResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigMainCancelResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigMainCancelResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
