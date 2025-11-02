package handler

import (
	"context"
	"fm-go-rpc/internal/codevasp/repository"
	cvpb "fm-go-rpc/pkg/code_vasp"
	"fm-go-rpc/types"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (s *CodeVaspServer) CodePutBeneficiaryTransferStatus(ctx context.Context, req *cvpb.CodePutBeneficiaryTransferStatusRequest) (*cvpb.CodePutBeneficiaryTransferStatusResponse, error) {
	// 자산 이전 종료 (온체인 전에 취소)
	// repository.InsertVaspApiRequestRecord()
	// 1. 요청의 transferId 에 해당하는 자산 이전 내역을 찾아서, status 를 업데이트
	vaspDepositRecord, err := repository.GetVaspDepositRecordByTransferId(req.TransferId)
	if err != nil {
		return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
	}
	// repository.UpsertVaspDepositRecord()
	tx, err := types.DB.Begin()
	if err != nil {
		return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
	}
	if vaspDepositRecord == nil {
		fmt.Println("[ERROR] CodePutBeneficiaryTransferStatus failed2:", err)
		return beneficiaryTransferStatusInvalidResp("UNKNOWN_TRANSFER_ID", req.TransferId), nil
	} else {
		switch vaspDepositRecord.TransferStatus {
		// 자산 이전 허가 요청만 완료한 transferId를 이용하여 자산 이전 종료
		case "pending":
			vaspDepositRecord.UpdatedAt = time.Now()
			vaspDepositRecord.VerificationStatus = req.Status
			vaspDepositRecord.TransferStatus = req.Status
			vaspDepositRecord.ReasonType = req.ReasonType
			// view.GetTransactionByHash(txId)으로 from, to, amount 확실한지 확인
			err := repository.UpsertVaspDepositRecord(tx, vaspDepositRecord)
			if err != nil {
				tx.Rollback()
				fmt.Println("[ERROR] CodePutBeneficiaryTransferStatus failed3:", err)
				return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
			}
		case "failed":
			// 블록체인 상에서 자산 이전 트랜잭션이 진행 중 실패한 경우
			vaspDepositRecord.UpdatedAt = time.Now()
			vaspDepositRecord.VerificationStatus = req.Status
			vaspDepositRecord.TransferStatus = req.Status
			vaspDepositRecord.ReasonType = req.ReasonType
			// view.GetTransactionByHash(txId)으로 from, to, amount 확실한지 확인
			err := repository.UpsertVaspDepositRecord(tx, vaspDepositRecord)
			if err != nil {
				tx.Rollback()
				fmt.Println("[ERROR] CodePutBeneficiaryTransferStatus failed3:", err)
				return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
			}
		case "processing", "wait-confirm", "confirmed":
			// 상태를 변경할 수 없는 transferId에 대해 송신 VASP 측에서 종료(취소) 요청을 보낸 경우
			return beneficiaryTransferStatusInvalidResp("ILLEGAL_STATEFLOW", req.TransferId), nil
		case "canceled":
			// 이미 취소된 경우 중복된 자산 이전 종료
			return &cvpb.CodePutBeneficiaryTransferStatusResponse{
				Result:     "normal",
				TransferId: req.TransferId,
			}, nil
		}
	}
	err = tx.Commit()
	if err != nil {
		return beneficiaryTransferStatusInvalidResp("UNKNOWN", req.TransferId), nil
	}
	return &cvpb.CodePutBeneficiaryTransferStatusResponse{
		Result:     "normal",
		TransferId: req.TransferId,
	}, nil
}

func beneficiaryTransferStatusInvalidResp(reasonType, transferId string) *cvpb.CodePutBeneficiaryTransferStatusResponse {
	return &cvpb.CodePutBeneficiaryTransferStatusResponse{
		Result:     "error",
		ReasonType: wrapperspb.String(reasonType),
		TransferId: transferId,
	}
}
