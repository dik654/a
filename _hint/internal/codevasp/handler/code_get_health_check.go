package handler

import (
	"context"
	cvpb "fm-go-rpc/pkg/code_vasp"
)

func (s *CodeVaspServer) CodeGetHealthCheck(ctx context.Context, req *cvpb.CodeGetHealthCheckRequest) (*cvpb.CodeGetHealthCheckResponse, error) {
	// 헬스체크
	return &cvpb.CodeGetHealthCheckResponse{}, nil
}
