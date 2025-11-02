package server

import (
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
	"github.com/KimDaeikk/fm-go-rpc/types"
)

func (s *FilecoinServer) MSigProposeJustSend(ctx context.Context, req *fmpb.MSigProposeSendRequest) (*fmpb.MSigProposeSendResponse, error) {
	msg, msgCID, err := message.MSigProposeJustSend(req.ToAddress, req.Amount)
	if err != nil {
		types.JsonLog.Errorf("error to make message: %v", err)
		return &fmpb.MSigProposeSendResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to make message: %v", err)
	}
	signedMessage, err := kms.SignMessage(0, types.SUB_AWS_KEY_ID, msg, msgCID)
	if err != nil {
		types.JsonLog.Errorf("error to sign message: %v", err)
		return &fmpb.MSigProposeSendResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to sign message: %v", err)
	}
	txCID, err := message.MpoolPush(signedMessage)
	if err != nil {
		types.JsonLog.Errorf("error to mpool push: %v", err)
		return &fmpb.MSigProposeSendResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to mpool push: %v", err)
	}
	return &fmpb.MSigProposeSendResponse{
		Success: true,
		Cid:     txCID,
	}, nil
}
