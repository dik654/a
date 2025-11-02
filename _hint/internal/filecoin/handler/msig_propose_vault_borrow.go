package handler

// import (
// 	"context"
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	"fm-go-rpc/internal/filecoin/message"
// 	"fm-go-rpc/types"

// 	fmpb "fm-go-rpc/pkg/filmountain"
// )

// func (s *FilecoinServer) MSigProposeVaultBorrow(ctx context.Context, req *fmpb.MSigProposeVaultBorrowRequest) (*fmpb.MSigProposeVaultBorrowResponse, error) {
// 	msg, msgCID, err := message.MSigProposeVaultBorrow(req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := kms.SignMessageFilecoin(1, types.SUB_AWS_KEY_ID, msg, msgCID)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigProposeVaultBorrowResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
