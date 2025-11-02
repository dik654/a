package server

import (
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/message"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
	"github.com/KimDaeikk/fm-go-rpc/types"
)

func (s *FilecoinServer) MSigMainCancel(ctx context.Context, req *fmpb.MSigMainCancelRequest) (*fmpb.MSigMainCancelResponse, error) {
	msg, msgCID, err := message.MSigMainCancel(uint8(req.MsigType), req.TxId)
	if err != nil {
		return &fmpb.MSigMainCancelResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to make message: %v", err)
	}
	signedMessage, err := kms.SignMessage(2, types.MAIN_AWS_KEY_ID, msg, msgCID)
	if err != nil {
		return &fmpb.MSigMainCancelResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to sign message: %v", err)
	}
	txCID, err := message.MpoolPush(signedMessage)
	if err != nil {
		return &fmpb.MSigMainCancelResponse{
			Success: false,
			Cid:     "",
		}, fmt.Errorf("error to mpool push: %v", err)
	}
	return &fmpb.MSigMainCancelResponse{
		Success: true,
		Cid:     txCID,
	}, nil
}
