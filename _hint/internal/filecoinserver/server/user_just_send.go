package server

import (
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
)

func (s *FilecoinServer) UserJustSend(ctx context.Context, req *fmpb.LotusSendRequest) (*fmpb.LotusSendResponse, error) {
	msg, msgCID, err := message.JustSendMessage(1, req.FromF1Address, req.ToAddress, req.Amount)
	if err != nil {
		return &fmpb.LotusSendResponse{}, fmt.Errorf("error to make message: %v", err)
	}

	signedMessage, err := kms.SignMessage(0, req.FromKeyId, msg, msgCID)
	if err != nil {
		return &fmpb.LotusSendResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to sign message: %v", err)
	}

	txCID, err := message.MpoolPush(signedMessage)
	if err != nil {
		return &fmpb.LotusSendResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to mpool push: %v", err)
	}
	return &fmpb.LotusSendResponse{
		Success: true,
		Cid:     txCID,
	}, nil
}
