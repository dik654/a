package handler

import (
	"context"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/proto/web_facade"
)

// PostUserWalletAddress는 사용자 지갑 주소를 등록합니다.
// _hint의 RegisterUserWalletAddress 로직을 기반으로 구현
func (h *WebFacadeHandler) PostUserWalletAddress(
	ctx context.Context,
	req *web_facade.PostUserWalletAddressRequest,
) (*web_facade.PostUserWalletAddressResponse, error) {
	h.logger.Info("사용자 지갑 주소 등록 요청", map[string]interface{}{
		"user_uuid": req.UserUuid,
		"network":   req.Network,
		"currency":  req.Currency,
	})

	// 네트워크 검증
	if req.Network != "ETH" && req.Network != "FIL" {
		return &web_facade.PostUserWalletAddressResponse{
			Success: false,
			Message: "지원하지 않는 네트워크입니다. ETH 또는 FIL만 지원합니다.",
		}, fmt.Errorf("지원하지 않는 네트워크: %s", req.Network)
	}

	// currency 기본값 설정 (network와 동일)
	currency := req.Currency
	if currency == "" {
		currency = req.Network
	}

	// DB에 지갑 주소가 있는지 확인 (deposit_address만 사용)
	existingWallet, err := h.walletRepository.GetByUserUUIDAndNetwork(ctx, req.UserUuid, req.Network)
	if err != nil {
		h.logger.Error("지갑 주소 정보 조회 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
			"network":   req.Network,
		})
		return &web_facade.PostUserWalletAddressResponse{
			Success: false,
			Message: "지갑 주소 정보 조회 중 오류가 발생했습니다.",
		}, fmt.Errorf("지갑 주소 정보 조회 실패: %w", err)
	}

	// 이미 존재한다면 종료 (deposit_address 반환)
	if existingWallet != nil && existingWallet.Address != "" {
		// DB에서 KMS Key ID 조회
		kmsKeyID, err := h.userKmsKeyIDRepository.GetDepositKeyID(ctx, req.UserUuid, req.Network)
		if err != nil || kmsKeyID == "" {
			// KMS Key ID가 없으면 기존 주소만 반환
			return &web_facade.PostUserWalletAddressResponse{
				Success:    true,
				Message:    "기존 지갑 주소 정보를 반환했습니다.",
				KmsKeyId:   "",
				EthAddress: existingWallet.Address,
				FilAddress: existingWallet.Address,
			}, nil
		}

		// KMS Key ID가 있으면 ETH와 FIL 주소 모두 조회
		ethAddress, err := h.userWalletService.GetEthereumAddress(ctx, kmsKeyID)
		if err != nil {
			h.logger.Error("Ethereum 주소 조회 실패", err, map[string]interface{}{
				"kms_key_id": kmsKeyID,
			})
			ethAddress = existingWallet.Address
		}

		filAddress, err := h.userWalletService.GetFilecoinAddress(ctx, kmsKeyID)
		if err != nil {
			h.logger.Error("Filecoin 주소 조회 실패", err, map[string]interface{}{
				"kms_key_id": kmsKeyID,
			})
			filAddress = existingWallet.Address
		}

		return &web_facade.PostUserWalletAddressResponse{
			Success:    true,
			Message:    "기존 지갑 주소 정보를 반환했습니다.",
			KmsKeyId:   kmsKeyID,
			EthAddress: ethAddress,
			FilAddress: filAddress,
		}, nil
	}

	// DB에 지갑 주소가 없다면 DB에 kms key id가 있는지 확인
	kmsKeyID, err := h.userKmsKeyIDRepository.GetDepositKeyID(ctx, req.UserUuid, req.Network)
	if err != nil {
		h.logger.Error("KMS Key ID 조회 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
		})
		// 에러는 무시하고 계속 진행 (새로 생성)
		kmsKeyID = ""
	}

	// DB에 kms key id는 존재한다면
	if kmsKeyID != "" {
		// 해당 key id 바탕으로 address를 얻어 DB에 저장
		walletAddress, err := h.userWalletService.GetEthereumAddress(ctx, kmsKeyID)
		if req.Network == "FIL" {
			walletAddress, err = h.userWalletService.GetFilecoinAddress(ctx, kmsKeyID)
		}

		if err == nil && walletAddress != "" {
			wallet := &repository.UserWalletAddress{
				UserUUID:  req.UserUuid,
				Network:   req.Network,
				Currency:  currency,
				Address:   walletAddress,
				KMSKeyID:  kmsKeyID,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			if err := h.walletRepository.Upsert(ctx, wallet); err != nil {
				h.logger.Error("지갑 주소 정보 저장 실패", err, map[string]interface{}{
					"user_uuid": req.UserUuid,
				})
			}

			// ETH와 FIL 주소 모두 조회하여 반환
			ethAddress, _ := h.userWalletService.GetEthereumAddress(ctx, kmsKeyID)
			filAddress, _ := h.userWalletService.GetFilecoinAddress(ctx, kmsKeyID)

			return &web_facade.PostUserWalletAddressResponse{
				Success:    true,
				Message:    "지갑 주소가 성공적으로 등록되었습니다.",
				KmsKeyId:   kmsKeyID,
				EthAddress: ethAddress,
				FilAddress: filAddress,
			}, nil
		}
	}

	// DB에 kms key id가 없다면 KMS에서 키 생성
	kmsKeyID, err = h.userWalletService.CreateKey(ctx, req.UserUuid)
	if err != nil {
		h.logger.Error("KMS Key 생성 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
		})
		return &web_facade.PostUserWalletAddressResponse{
			Success: false,
			Message: "KMS Key 생성 중 오류가 발생했습니다.",
		}, fmt.Errorf("KMS Key 생성 실패: %w", err)
	}

	// 생성한 KMS Key ID를 DB에 저장
	if err := h.userKmsKeyIDRepository.UpsertDepositKeyID(ctx, req.UserUuid, req.Network, kmsKeyID); err != nil {
		h.logger.Error("KMS Key ID 저장 실패", err, map[string]interface{}{
			"user_uuid":  req.UserUuid,
			"kms_key_id": kmsKeyID,
		})
		// 저장 실패해도 계속 진행 (KMS에는 생성되었으므로)
	}

	// 등록한 kms key id를 바탕으로 address 도출
	var walletAddress string
	if req.Network == "ETH" {
		walletAddress, err = h.userWalletService.GetEthereumAddress(ctx, kmsKeyID)
	} else {
		walletAddress, err = h.userWalletService.GetFilecoinAddress(ctx, kmsKeyID)
	}

	if err != nil {
		h.logger.Error("지갑 주소 조회 실패", err, map[string]interface{}{
			"kms_key_id": kmsKeyID,
			"network":    req.Network,
		})
		return &web_facade.PostUserWalletAddressResponse{
			Success: false,
			Message: "지갑 주소 조회 중 오류가 발생했습니다.",
		}, fmt.Errorf("지갑 주소 조회 실패: %w", err)
	}

	// 도출한 address를 wallet address db에 저장 (deposit_address에 저장)
	wallet := &repository.UserWalletAddress{
		UserUUID:  req.UserUuid,
		Network:   req.Network,
		Currency:  currency,
		Address:   walletAddress,
		KMSKeyID:  kmsKeyID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.walletRepository.Upsert(ctx, wallet); err != nil {
		h.logger.Error("지갑 주소 정보 저장 실패", err, map[string]interface{}{
			"user_uuid": req.UserUuid,
		})
		return &web_facade.PostUserWalletAddressResponse{
			Success: false,
			Message: "지갑 주소 정보 저장 중 오류가 발생했습니다.",
		}, fmt.Errorf("지갑 주소 정보 저장 실패: %w", err)
	}

	// ETH와 FIL 주소 모두 조회하여 반환
	ethAddress, _ := h.userWalletService.GetEthereumAddress(ctx, kmsKeyID)
	filAddress, _ := h.userWalletService.GetFilecoinAddress(ctx, kmsKeyID)

	h.logger.Info("사용자 지갑 주소 등록 완료", map[string]interface{}{
		"user_uuid":   req.UserUuid,
		"network":     req.Network,
		"currency":    currency,
		"kms_key_id":  kmsKeyID,
		"eth_address": ethAddress,
		"fil_address": filAddress,
	})

	return &web_facade.PostUserWalletAddressResponse{
		Success:    true,
		Message:    "지갑 주소가 성공적으로 등록되었습니다.",
		KmsKeyId:   kmsKeyID,
		EthAddress: ethAddress,
		FilAddress: filAddress,
	}, nil
}
