package server

// import (
// 	"context"
// 	"fmt"

// 	fmpb "fm-go-rpc/pkg/filmountain"
// 	"fm-go-rpc/types"

// 	"fm-go-rpc/internal/filecoin/kms"
// 	"fm-go-rpc/internal/filecoin/message"
// 	"fm-go-rpc/internal/filecoin/query"
// 	"fm-go-rpc/internal/filecoin/query/models"
// )

// type walletType uint8

// const (
// 	_ walletType = iota
// 	lpWallet
// 	bpWallet
// )

// // input으로 lp bp여부 확인 및 alias시 해당 정보 추가
// func (s *FilecoinServer) KmsGenerateKey(ctx context.Context, req *fmpb.GenerateKeyRequest) (*fmpb.GenerateKeyResponse, error) {
// 	keyId, err := kms.DescribeKey(req.Uuid, req.WalletType)
// 	if keyId != "" && err == nil {
// 		types.JsonLog.Errorf("aws kms key alias already exist: %s", keyId)
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "이미 존재하는 키입니다",
// 			Success: false,
// 		}, fmt.Errorf("aws kms key alias already exist")
// 	}

// 	keyId, err = kms.CreateKey()
// 	if err != nil {
// 		types.JsonLog.Errorf("error create aws kms key: %v", err)
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(0)",
// 			Success: false,
// 		}, fmt.Errorf("error create aws kms key: %v", err)
// 	}

// 	err = kms.AliasKey(keyId, req.Uuid, req.WalletType)
// 	if err != nil {
// 		types.JsonLog.Errorf("error alias aws key: %v", err)
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(1)",
// 			Success: false,
// 		}, fmt.Errorf("error alias aws key: %v", err)
// 	}

// 	derPublicKey, err := kms.GetPublicKey(keyId)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to get public key: %v", err)
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(2)",
// 			Success: false,
// 		}, fmt.Errorf("error to get public key: %v", err)
// 	}

// 	f1Address, err := kms.PublicKeyToF1Address(derPublicKey)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to public key to f1 address: %v", err)
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(3)",
// 			Success: false,
// 		}, fmt.Errorf("error to get public key: %v", err)
// 	}

// 	var updateWallet *models.Wallet
// 	switch walletType(req.WalletType) {
// 	case lpWallet:
// 		lpKeyId := keyId
// 		lpF1Address := f1Address
// 		updateWallet = &models.Wallet{
// 			Uuid:        req.Uuid, // 업데이트할 uuid (WHERE 조건)
// 			LpKeyID:     &lpKeyId,
// 			LpF1Address: &lpF1Address,
// 		}
// 	case bpWallet:
// 		bpKeyId := keyId
// 		bpF1Address := f1Address
// 		updateWallet = &models.Wallet{
// 			Uuid:        req.Uuid, // 업데이트할 uuid (WHERE 조건)
// 			BpKeyID:     &bpKeyId,
// 			BpF1Address: &bpF1Address,
// 		}

// 		// send로 f0 주소 활성화
// 		msg, msgCID, err := message.JustSendMessage(2, types.SUB_AWS_ADDRESS, bpF1Address, "1")
// 		if err != nil {
// 			types.JsonLog.Errorf("error to make message: %v", err)
// 			return &fmpb.GenerateKeyResponse{
// 				Message: "f0 주소 활성화에 실패하였습니다(0)",
// 				Success: false,
// 			}, fmt.Errorf("error to make message: %v", err)
// 		}

// 		signedMessage, err := kms.SignMessageFilecoin(1, types.SUB_AWS_KEY_ID, msg, msgCID)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to sign message: %v", err)
// 			return &fmpb.GenerateKeyResponse{
// 				Message: "f0 주소 활성화에 실패하였습니다(1)",
// 				Success: false,
// 			}, fmt.Errorf("error to sign message: %v", err)
// 		}

// 		_, err = message.MpoolPush(signedMessage)
// 		if err != nil {
// 			types.JsonLog.Errorf("error to mpool push: %v", err)
// 			return &fmpb.GenerateKeyResponse{
// 				Message: "f0 주소 활성화에 실패하였습니다(2)",
// 				Success: false,
// 			}, fmt.Errorf("error to mpool push: %v", err)
// 		}
// 	}

// 	err = query.UpdateWalletDetails(updateWallet)
// 	if err != nil {
// 		types.JsonLog.Errorf("error to update: %v", err)
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(5)",
// 			Success: false,
// 		}, fmt.Errorf("error to update: %v", err)
// 	}

// 	return &fmpb.GenerateKeyResponse{
// 		Message: "키가 성공적으로 생성되었습니다",
// 		Success: true,
// 	}, nil
// }
