package handler

// import (
// 	"context"

// 	"fm-go-rpc/internal/filecoin/query"
// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"
// )

// func (s *FilecoinServer) UserSignUp(ctx context.Context, req *fmpb.UserSignUpRequest) (*fmpb.UserSignUpResponse, error) {
// 	err := query.InsertSignUp(req.Uuid)
// 	if err != nil {
// 		types.JsonLog.Errorf("fail to user signup: %v", err)
// 		return &fmpb.UserSignUpResponse{
// 			Success: false,
// 		}, nil
// 	}
// 	return &fmpb.UserSignUpResponse{
// 		Success: true,
// 	}, nil
// }
