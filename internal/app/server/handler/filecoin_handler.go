package handler

import (
	"context"

	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/proto/filecoin"
)

// FilecoinHandler는 FilecoinService의 gRPC 핸들러입니다.
type FilecoinHandler struct {
	filecoin.UnimplementedFilecoinServiceServer
	logger            logger.Logger
	filecoinRpcClient filecoin_rpc.FilecoinRPCClient
}

// NewFilecoinHandler는 새로운 FilecoinHandler를 생성합니다.
func NewFilecoinHandler(
	logger logger.Logger,
	filecoinRpcClient filecoin_rpc.FilecoinRPCClient,
) *FilecoinHandler {
	return &FilecoinHandler{
		logger:            logger,
		filecoinRpcClient: filecoinRpcClient,
	}
}

// SendMessage는 메시지를 전송합니다.
func (h *FilecoinHandler) SendMessage(
	ctx context.Context,
	req *filecoin.SendMessageRequest,
) (*filecoin.SendMessageResponse, error) {
	h.logger.Info("Filecoin 메시지 전송", map[string]interface{}{
		"from":   req.From,
		"to":     req.To,
		"value":  req.Value,
		"method": req.Method,
	})

	// 메시지 구조 생성
	message := &filecoin_rpc.Message{
		From:       req.From,
		To:         req.To,
		Value:      req.Value,
		Method:     req.Method,
		Params:     req.Params,
		GasLimit:   req.GasLimit,
		GasFeeCap:  req.GasPrice, // GasPrice를 GasFeeCap으로 사용
		GasPremium: "0",          // GasPremium은 MpoolPushMessage에서 자동 설정
		Nonce:      req.Nonce,
	}

	// MpoolPushMessage를 사용하여 메시지 전송 (자동 서명 및 가스 추정)
	signedMsg, err := h.filecoinRpcClient.MpoolPushMessage(ctx, message)
	if err != nil {
		h.logger.Error("메시지 전송 실패", err, map[string]interface{}{
			"from": req.From,
			"to":   req.To,
		})
		return &filecoin.SendMessageResponse{
			Success: false,
			Message: "메시지 전송 실패: " + err.Error(),
		}, nil
	}

	// SignedMessage를 체인에 푸시
	cid, err := h.filecoinRpcClient.MpoolPush(ctx, signedMsg)
	if err != nil {
		h.logger.Error("트랜잭션 푸시 실패", err, map[string]interface{}{
			"from": req.From,
			"to":   req.To,
		})
		return &filecoin.SendMessageResponse{
			Success: false,
			Message: "트랜잭션 푸시 실패: " + err.Error(),
		}, nil
	}

	h.logger.Info("메시지 전송 완료", map[string]interface{}{
		"cid": cid,
	})

	return &filecoin.SendMessageResponse{
		Success: true,
		Message: "메시지가 성공적으로 전송되었습니다",
		Cid:     cid,
	}, nil
}

// WaitForMessage는 메시지가 체인에 포함될 때까지 대기합니다.
func (h *FilecoinHandler) WaitForMessage(
	ctx context.Context,
	req *filecoin.WaitForMessageRequest,
) (*filecoin.WaitForMessageResponse, error) {
	h.logger.Info("Filecoin 메시지 대기", map[string]interface{}{
		"cid":        req.Cid,
		"confidence": req.Confidence,
	})

	// CID 검증
	if req.Cid == "" {
		return &filecoin.WaitForMessageResponse{
			Success: false,
			Message: "CID가 필요합니다",
		}, nil
	}

	// StateWaitMsg를 사용하여 메시지 대기
	confidence := req.Confidence
	if confidence == 0 {
		confidence = 1 // 기본값 1
	}

	receipt, err := h.filecoinRpcClient.StateWaitMsg(ctx, req.Cid, confidence)
	if err != nil {
		h.logger.Error("메시지 대기 실패", err, map[string]interface{}{
			"cid":        req.Cid,
			"confidence": confidence,
		})
		return &filecoin.WaitForMessageResponse{
			Success: false,
			Message: "메시지 대기 실패: " + err.Error(),
		}, nil
	}

	h.logger.Info("메시지 확인 완료", map[string]interface{}{
		"cid":       req.Cid,
		"exit_code": receipt.ExitCode,
		"gas_used":  receipt.GasUsed,
	})

	return &filecoin.WaitForMessageResponse{
		Success: true,
		Message: "메시지가 성공적으로 확인되었습니다",
		Receipt: &filecoin.MessageReceipt{
			ExitCode: receipt.ExitCode,
			GasUsed:  receipt.GasUsed,
			// Return 필드는 protobuf 정의에 없으므로 생략
		},
	}, nil
}

// GetChainHead는 현재 체인 헤드를 조회합니다.
func (h *FilecoinHandler) GetChainHead(
	ctx context.Context,
	req *filecoin.GetChainHeadRequest,
) (*filecoin.GetChainHeadResponse, error) {
	h.logger.Info("Filecoin 체인 헤드 조회", nil)

	// RPC를 통해 체인 헤드 조회
	head, err := h.filecoinRpcClient.ChainHead(ctx)
	if err != nil {
		h.logger.Error("Filecoin 체인 헤드 조회 실패", err, nil)
		return &filecoin.GetChainHeadResponse{
			Success: false,
			Message: "체인 헤드 조회 실패: " + err.Error(),
		}, nil
	}

	// CIDs 변환
	cids := make([]string, 0, len(head.Cids))
	for _, cidStruct := range head.Cids {
		cids = append(cids, cidStruct.CID)
	}

	return &filecoin.GetChainHeadResponse{
		Success: true,
		Message: "체인 헤드를 성공적으로 조회했습니다",
		ChainHead: &filecoin.ChainHead{
			Height: head.Height,
			Cids:   cids,
		},
	}, nil
}

// GetMessage는 메시지를 조회합니다.
func (h *FilecoinHandler) GetMessage(
	ctx context.Context,
	req *filecoin.GetMessageRequest,
) (*filecoin.GetMessageResponse, error) {
	h.logger.Info("Filecoin 메시지 조회", map[string]interface{}{
		"cid": req.Cid,
	})

	// RPC를 통해 메시지 조회
	message, err := h.filecoinRpcClient.ChainGetMessage(ctx, req.Cid)
	if err != nil {
		h.logger.Error("Filecoin 메시지 조회 실패", err, map[string]interface{}{
			"cid": req.Cid,
		})
		return &filecoin.GetMessageResponse{
			Success: false,
			Message: "메시지 조회 실패: " + err.Error(),
		}, nil
	}

	return &filecoin.GetMessageResponse{
		Success: true,
		Message: "메시지를 성공적으로 조회했습니다",
		FilecoinMessage: &filecoin.Message{
			To:       message.To,
			From:     message.From,
			Nonce:    message.Nonce,
			Value:    message.Value,
			Method:   message.Method,
			Params:   message.Params,
			GasLimit: message.GasLimit,
			GasPrice: message.GasFeeCap,
		},
	}, nil
}

// GetReceipt는 메시지 영수증을 조회합니다.
func (h *FilecoinHandler) GetReceipt(
	ctx context.Context,
	req *filecoin.GetReceiptRequest,
) (*filecoin.GetReceiptResponse, error) {
	h.logger.Info("Filecoin 영수증 조회", map[string]interface{}{
		"cid": req.Cid,
	})

	// CID 검증
	if req.Cid == "" {
		return &filecoin.GetReceiptResponse{
			Success: false,
			Message: "CID가 필요합니다",
		}, nil
	}

	// RPC를 통해 영수증 조회
	receipt, err := h.filecoinRpcClient.StateGetReceipt(ctx, req.Cid)
	if err != nil {
		h.logger.Error("영수증 조회 실패", err, map[string]interface{}{
			"cid": req.Cid,
		})
		return &filecoin.GetReceiptResponse{
			Success: false,
			Message: "영수증 조회 실패: " + err.Error(),
		}, nil
	}

	h.logger.Info("영수증 조회 완료", map[string]interface{}{
		"cid":       req.Cid,
		"exit_code": receipt.ExitCode,
		"gas_used":  receipt.GasUsed,
	})

	return &filecoin.GetReceiptResponse{
		Success: true,
		Message: "영수증을 성공적으로 조회했습니다",
		Receipt: &filecoin.MessageReceipt{
			ExitCode: receipt.ExitCode,
			GasUsed:  receipt.GasUsed,
			// Return 필드는 protobuf 정의에 없으므로 생략
		},
	}, nil
}

// GetBalance는 주소의 잔액을 조회합니다.
func (h *FilecoinHandler) GetBalance(
	ctx context.Context,
	req *filecoin.GetBalanceRequest,
) (*filecoin.GetBalanceResponse, error) {
	h.logger.Info("Filecoin 잔액 조회", map[string]interface{}{
		"address": req.Address,
	})

	// 주소 검증
	if req.Address == "" {
		return &filecoin.GetBalanceResponse{
			Success: false,
			Message: "주소가 필요합니다",
		}, nil
	}

	// RPC를 통해 액터 정보 조회 (잔액 포함)
	actor, err := h.filecoinRpcClient.StateGetActor(ctx, req.Address)
	if err != nil {
		h.logger.Error("잔액 조회 실패", err, map[string]interface{}{
			"address": req.Address,
		})
		return &filecoin.GetBalanceResponse{
			Success: false,
			Message: "잔액 조회 실패: " + err.Error(),
			Address: req.Address,
		}, nil
	}

	// Balance 필드 추출
	balance := "0"
	if balanceVal, ok := actor["Balance"].(string); ok {
		balance = balanceVal
	}

	h.logger.Info("잔액 조회 완료", map[string]interface{}{
		"address": req.Address,
		"balance": balance,
	})

	return &filecoin.GetBalanceResponse{
		Success: true,
		Message: "잔액을 성공적으로 조회했습니다",
		Balance: balance,
		Address: req.Address,
	}, nil
}
