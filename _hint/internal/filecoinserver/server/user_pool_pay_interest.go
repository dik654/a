package server

import (
	"context"

	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
)

func (s *FilecoinServer) UserPoolPayInterest(ctx context.Context, req *fmpb.UserPoolPayInterestRequest) (*fmpb.UserPoolPayInterestResponse, error) {
	// req.UserId
	// bp_borrow_info UPDATE
	// bp_borrow_records INSERT
	return &fmpb.UserPoolPayInterestResponse{}, nil
}
