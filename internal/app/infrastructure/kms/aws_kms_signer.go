package kms

import (
	"fmt"
	"math/big"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/ethereum/go-ethereum/core/types"

	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// AWSKMSSigner는 AWS KMS를 사용하여 트랜잭션에 서명하는 구조체입니다.
type AWSKMSSigner struct {
	kmsClient *kms.KMS
	logger    logger.Logger
	region    string
}

// NewAWSKMSSigner는 새로운 AWS KMS Signer를 생성합니다.
func NewAWSKMSSigner(accessKey, secretKey, region string, logger logger.Logger) (*AWSKMSSigner, error) {
	if accessKey == "" || secretKey == "" {
		return nil, fmt.Errorf("AWS KMS 자격 증명이 설정되지 않았습니다")
	}

	if region == "" {
		region = "ap-northeast-2" // 기본 리전
	}

	// AWS 세션 생성
	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String(region),
		Credentials: credentials.NewStaticCredentials(accessKey, secretKey, ""),
	})
	if err != nil {
		return nil, fmt.Errorf("AWS 세션 생성 실패: %w", err)
	}

	// KMS 클라이언트 생성
	kmsClient := kms.New(sess)

	logger.Info("AWS KMS Signer 초기화 완료", map[string]interface{}{
		"region": region,
	})

	return &AWSKMSSigner{
		kmsClient: kmsClient,
		logger:    logger,
		region:    region,
	}, nil
}

// SignTransaction은 트랜잭션에 KMS로 서명합니다.
func (s *AWSKMSSigner) SignTransaction(tx *types.Transaction, keyId string, chainID *big.Int) (*types.Transaction, error) {
	if tx == nil {
		return nil, fmt.Errorf("트랜잭션이 nil입니다")
	}
	if keyId == "" {
		return nil, fmt.Errorf("KMS Key ID가 설정되지 않았습니다")
	}
	if chainID == nil {
		return nil, fmt.Errorf("Chain ID가 설정되지 않았습니다")
	}

	// 1. EIP-155 signer 생성
	signer := types.NewEIP155Signer(chainID)
	txHash := signer.Hash(tx)

	s.logger.Debug("트랜잭션 해시 계산 완료", map[string]interface{}{
		"tx_hash":  txHash.Hex(),
		"chain_id": chainID.String(),
	})

	// 2. KMS로 서명
	signInput := &kms.SignInput{
		KeyId:            aws.String(keyId),
		Message:          txHash.Bytes(),
		MessageType:      aws.String("DIGEST"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}

	signOutput, err := s.kmsClient.Sign(signInput)
	if err != nil {
		return nil, fmt.Errorf("KMS 서명 실패: %w", err)
	}

	s.logger.Debug("KMS 서명 완료", map[string]interface{}{
		"key_id": keyId,
	})

	// 3. ECDSA 서명 파싱
	r, sigS, err := ParseECDSASignature(signOutput.Signature)
	if err != nil {
		return nil, fmt.Errorf("서명 파싱 실패: %w", err)
	}

	// 4. R, S를 32바이트로 변환
	rBytes := r.FillBytes(make([]byte, 32))
	sBytes := sigS.FillBytes(make([]byte, 32))
	sigBytes := append(rBytes, sBytes...)

	// 5. 공개키 가져오기
	s.logger.Info("공개키 조회 시작", map[string]interface{}{
		"key_id": keyId,
	})
	
	pubKey, err := GetPublicKey(s.kmsClient, keyId)
	if err != nil {
		s.logger.Error("공개키 조회 실패 상세", err, map[string]interface{}{
			"key_id": keyId,
		})
		return nil, fmt.Errorf("공개키 조회 실패: %w", err)
	}
	
	s.logger.Info("공개키 조회 성공", map[string]interface{}{
		"key_id":         keyId,
		"pubkey_length": len(pubKey),
	})

	// 6. Recovery ID 계산
	recoveryID := CalculateRecoveryID(rBytes, sBytes, txHash.Bytes(), pubKey)
	if recoveryID == -1 {
		return nil, fmt.Errorf("Recovery ID 계산 실패")
	}

	s.logger.Debug("Recovery ID 계산 완료", map[string]interface{}{
		"recovery_id": recoveryID,
	})

	// 7. 최종 서명 생성 (65 bytes: R(32) + S(32) + V(1))
	finalSig := append(sigBytes, byte(recoveryID))

	// 8. 서명된 트랜잭션 반환
	signedTx, err := tx.WithSignature(signer, finalSig)
	if err != nil {
		return nil, fmt.Errorf("서명 적용 실패: %w", err)
	}

	s.logger.Info("트랜잭션 서명 완료", map[string]interface{}{
		"tx_hash":  signedTx.Hash().Hex(),
		"chain_id": chainID.String(),
	})

	return signedTx, nil
}
