package server

import (
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/view"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
)

func (s *FilecoinServer) UserPoolGetZfilBalance(ctx context.Context, req *fmpb.UserPoolGetZfilBalanceRequest) (*fmpb.UserPoolGetZfilBalanceResponse, error) {
	// balance, err := view.UserPoolMaxWithdraw(req.FromF1Address)
	balance, err := view.UserPoolBalanceOf(req.FromF1Address)
	if err != nil {
		return &fmpb.UserPoolGetZfilBalanceResponse{
			Success: false,
			Balance: "",
		}, fmt.Errorf("error to get user zfil balance: %v", err)
	}
	return &fmpb.UserPoolGetZfilBalanceResponse{
		Success: true,
		Balance: balance,
	}, nil
}
