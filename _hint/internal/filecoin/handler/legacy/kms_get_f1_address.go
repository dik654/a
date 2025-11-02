package server

// import (
// 	"context"
// 	"fmt"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"
// )

// func (s *FilecoinServer) KmsGetF1Address(ctx context.Context, req *fmpb.GetF1AddressRequest) (*fmpb.GetF1AddressResponse, error) {
// 	derPublicKey, err := kms.GetPublicKey(req.KeyId)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to get public key: %v", err)
// 		return &fmpb.GetF1AddressResponse{
// 			Message: "Filecoin 주소 변환에 실패하였습니다(0)",
// 			Success: false,
// 		}, fmt.Errorf("error to get public key: %v", err)
// 	}

// 	f1Address, err := kms.PublicKeyToF1Address(derPublicKey)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to get f1 address: %v", err)
// 		return &fmpb.GetF1AddressResponse{
// 			Message: "Filecoin 주소 변환에 실패하였습니다(1)",
// 			Success: false,
// 		}, fmt.Errorf("error to get f1 address: %v", err)
// 	}

// 	return &fmpb.GetF1AddressResponse{
// 		Message: f1Address,
// 		Success: true,
// 	}, nil
// }
