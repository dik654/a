package server

import (
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	"github.com/KimDaeikk/fm-go-rpc/types"

	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
)

func (s *FilecoinServer) MSigProposeVaultBorrow(ctx context.Context, req *fmpb.MSigProposeVaultBorrowRequest) (*fmpb.MSigProposeVaultBorrowResponse, error) {
	msg, msgCID, err := message.MSigProposeVaultBorrow(req.Amount)
	if err != nil {
		return &fmpb.MSigProposeVaultBorrowResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to make message: %v", err)
	}
	signedMessage, err := kms.SignMessage(1, types.SUB_AWS_KEY_ID, msg, msgCID)
	if err != nil {
		return &fmpb.MSigProposeVaultBorrowResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to sign message: %v", err)
	}
	txCID, err := message.MpoolPush(signedMessage)
	if err != nil {
		return &fmpb.MSigProposeVaultBorrowResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to mpool push: %v", err)
	}
	return &fmpb.MSigProposeVaultBorrowResponse{
		Success: true,
		Cid:     txCID,
	}, nil
}
