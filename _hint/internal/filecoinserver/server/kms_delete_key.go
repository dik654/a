package server

import (
	"context"
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/kms"
	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
)

func (s *FilecoinServer) KmsDeleteKey(ctx context.Context, req *fmpb.DeleteKeyRequest) (*fmpb.DeleteKeyResponse, error) {
	success, err := kms.DeleteKey(req.KeyId)
	if err != nil {
		return &fmpb.DeleteKeyResponse{
			Message: "키 삭제에 실패하였습니다",
			Success: false,
		}, fmt.Errorf("error delete aws kms key: %v", err)
	}

	return &fmpb.DeleteKeyResponse{
		Message: "키 삭제가 예약되었습니다",
		Success: success,
	}, nil
}
