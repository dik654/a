package handler

import (
	"context"
	"fm-go-rpc/internal/codevasp/repository"
	"fm-go-rpc/internal/errs"
	cvpb "fm-go-rpc/pkg/code_vasp"

	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (s *CodeVaspServer) CodeGetOriginatorTransferStatus(ctx context.Context, req *cvpb.CodeGetOriginatorTransferStatusRequest) (*cvpb.CodeGetOriginatorTransferStatusResponse, error) {
	// 트랜잭션 상태 조회
	// repository.InsertVaspApiRequestRecord()
	// 1. 요청으로 전달받은 withdraw transferId 에 해당하는 자산이전 정보를 DB 에서 찾아서 status 값과 txid, vout 을 찾아서 응답 (txid, vout 값은 있을 경우에만 메시지에 추가)
	vaspWithdrawRecord, err := repository.GetVaspWithdrawRecordByTransferId(req.TransferId)
	if err != nil {
		return &cvpb.CodeGetOriginatorTransferStatusResponse{}, errs.MapToGRPCError(err)
	}
	resp := &cvpb.CodeGetOriginatorTransferStatusResponse{
		Status: vaspWithdrawRecord.TransferStatus,
	}

	// txid가 빈 문자열이 아닐 때만 세팅
	if vaspWithdrawRecord.TxID != "" {
		resp.Txid = wrapperspb.String(vaspWithdrawRecord.TxID)
	}

	// vout이 NULL이 아니고 값이 있을 때만 세팅
	if vaspWithdrawRecord.Vout != "" {
		resp.Vout = wrapperspb.String(vaspWithdrawRecord.Vout)
	}

	return resp, nil
}
