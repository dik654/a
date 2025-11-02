package server

// import (
// 	"context"
// 	"fmt"

// 	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
// 	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
// 	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
// 	"github.com/KimDaeikk/fm-go-rpc/types"
// )

// func (s *FilecoinServer) MSigProposePoolPayBorrowed(ctx context.Context, req *fmpb.MSigProposePoolPayBorrowedRequest) (*fmpb.MSigProposePoolPayBorrowedResponse, error) {
// 	msg, msgCID, err := message.MSigProposePoolPayBorrowed(req.ToFilAddress, req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := kms.SignMessage(1,types.SUB_AWS_KEY_ID, msg, msgCID)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := message.MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	return &fmpb.MSigProposePoolPayBorrowedResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
