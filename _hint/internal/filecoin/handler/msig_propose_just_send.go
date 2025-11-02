package handler

// import (
// 	"context"
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	"fm-go-rpc/internal/filecoin/message"
// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"
// )

// func (s *FilecoinServer) MSigProposeJustSend(ctx context.Context, req *fmpb.MSigProposeSendRequest) (*fmpb.MSigProposeSendResponse, error) {
// 	msg, msgCID, err := message.MSigProposeJustSend(req.ToAddress, req.Amount)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to make message: %v", err)
// 		return &fmpb.MSigProposeSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := kms.SignMessageFilecoin(0, types.SUB_AWS_KEY_ID, msg, msgCID)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to sign message: %v", err)
// 		return &fmpb.MSigProposeSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to mpool push: %v", err)
// 		return &fmpb.MSigProposeSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigProposeSendResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
