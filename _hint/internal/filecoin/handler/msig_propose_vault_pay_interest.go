package handler

// import (
// 	"context"
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	"fm-go-rpc/internal/filecoin/message"
// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"
// )

// func (s *FilecoinServer) MSigProposeVaultPushFund(ctx context.Context, req *fmpb.MSigProposeVaultPushFundRequest) (*fmpb.MSigProposeVaultPushFundResponse, error) {
// 	msg, msgCID, err := message.MSigProposeVaultPushFund(req.MinerId, req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPushFundResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := kms.SignMessageFilecoin(1, types.SUB_AWS_KEY_ID, msg, msgCID)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPushFundResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPushFundResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigProposeVaultPushFundResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
