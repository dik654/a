package handler

import (
	"context"
	ethpb "fm-go-rpc/pkg/ethereum"
)

func (s *EthereumServer) PostMSigCancel(ctx context.Context, req *ethpb.PostMSigCancelRequest) (*ethpb.PostMSigCancelResponse, error) {

	return &ethpb.PostMSigCancelResponse{}, nil
}
