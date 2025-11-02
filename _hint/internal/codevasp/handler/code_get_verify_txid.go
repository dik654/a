package handler

import (
	"context"
	"fm-go-rpc/internal/codevasp/repository"
	"fm-go-rpc/internal/errs"
	cvpb "fm-go-rpc/pkg/code_vasp"
)

func (s *CodeVaspServer) CodeGetVerifyTxid(ctx context.Context, req *cvpb.CodeGetVerifyTxidRequest) (*cvpb.CodeGetVerifyTxidResponse, error) {
	// TXID로 VASP 찾기
	// repository.InsertVaspApiRequestRecord()
	// 1. Currency에 관계 없이 TXID를 조회
	record, err := repository.GetVaspWithdrawRecordByTxID(req.Txid)
	if err != nil {
		return nil, errs.MapToGRPCError(err)
	}

	if record == nil {
		record, err := repository.GetVaspDepositRecordByTxID(req.Txid)
		if err != nil {
			return nil, errs.MapToGRPCError(err)
		}

		if record == nil {
			return &cvpb.CodeGetVerifyTxidResponse{
				Result: "invalid",
			}, nil
		}
	}
	return &cvpb.CodeGetVerifyTxidResponse{
		Result: "valid",
	}, nil
}
