package server

import (
	"context"

	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
)

func (s *FilecoinServer) UserPoolPayBorrowed(ctx context.Context, req *fmpb.UserPoolPayBorrowedRequest) (*fmpb.UserPoolPayBorrowedResponse, error) {
	// bp_tx_records UPDATE
	// bp_fee_records INSERT
	return &fmpb.UserPoolPayBorrowedResponse{}, nil
}
