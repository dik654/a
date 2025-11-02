package kms

import (
	"encoding/asn1"
	"fmt"
	"math/big"

	"new-fm-go-rpc/internal/app/infrastructure/logger"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
	ethcrypto "github.com/ethereum/go-ethereum/crypto"
	filcrypto "github.com/filecoin-project/go-state-types/crypto"
	"github.com/minio/blake2b-simd"
)

// FilecoinKMSSigner는 Filecoin 트랜잭션 서명을 담당합니다.
type FilecoinKMSSigner struct {
	kmsClient *kms.KMS
	logger    logger.Logger
}

// NewFilecoinKMSSigner는 새로운 Filecoin KMS Signer를 생성합니다.
func NewFilecoinKMSSigner(accessKey, secretKey, region string, logger logger.Logger) (*FilecoinKMSSigner, error) {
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

	logger.Info("Filecoin KMS Signer 초기화 완료", map[string]interface{}{
		"region": region,
	})

	return &FilecoinKMSSigner{
		kmsClient: kmsClient,
		logger:    logger,
	}, nil
}

// SignMessage는 Filecoin 메시지를 KMS로 서명합니다.
// messageCID는 CBOR 인코딩된 메시지의 CID입니다.
func (s *FilecoinKMSSigner) SignMessage(keyId string, messageCID []byte) (filcrypto.Signature, error) {
	// 1. Blake2b-256 해싱
	hashedMessage := blake2b.Sum256(messageCID)

	s.logger.Debug("Filecoin 메시지 해싱 완료", map[string]interface{}{
		"key_id":      keyId,
		"cid_length":  len(messageCID),
		"hash_length": len(hashedMessage),
	})

	// 2. KMS로 서명
	signInput := &kms.SignInput{
		KeyId:            aws.String(keyId),
		Message:          hashedMessage[:],
		MessageType:      aws.String("DIGEST"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}

	signOutput, err := s.kmsClient.Sign(signInput)
	if err != nil {
		s.logger.Error("KMS 서명 실패", err, map[string]interface{}{
			"key_id": keyId,
		})
		return filcrypto.Signature{}, fmt.Errorf("KMS 서명 실패: %w", err)
	}

	s.logger.Debug("KMS 서명 완료", map[string]interface{}{
		"key_id":           keyId,
		"signature_length": len(signOutput.Signature),
	})

	// 3. ASN.1 DER 디코딩
	var ecdsaSig ECDSASignature
	_, err = asn1.Unmarshal(signOutput.Signature, &ecdsaSig)
	if err != nil {
		s.logger.Error("ASN.1 디코딩 실패", err, map[string]interface{}{
			"key_id": keyId,
		})
		return filcrypto.Signature{}, fmt.Errorf("ASN.1 디코딩 실패: %w", err)
	}

	// 4. S 값 정규화 (S > N/2이면 N - S로 변환)
	if ecdsaSig.S.Cmp(new(big.Int).Div(secp256k1N, big.NewInt(2))) > 0 {
		ecdsaSig.S.Sub(secp256k1N, ecdsaSig.S)
	}

	// 5. R, S를 32바이트로 변환
	rBytes := ecdsaSig.R.FillBytes(make([]byte, 32))
	sBytes := ecdsaSig.S.FillBytes(make([]byte, 32))

	// 6. 공개키 가져오기
	pubKeyBytes, err := GetPublicKey(s.kmsClient, keyId)
	if err != nil {
		s.logger.Error("공개키 조회 실패", err, map[string]interface{}{
			"key_id": keyId,
		})
		return filcrypto.Signature{}, fmt.Errorf("공개키 조회 실패: %w", err)
	}

	s.logger.Debug("공개키 조회 완료", map[string]interface{}{
		"key_id":        keyId,
		"pubkey_length": len(pubKeyBytes),
	})

	// 7. Recovery ID 계산
	recoveryID := s.calculateRecoveryID(rBytes, sBytes, hashedMessage[:], pubKeyBytes)
	if recoveryID == -1 {
		s.logger.Error("Recovery ID 계산 실패", fmt.Errorf("recovery ID = -1"), map[string]interface{}{
			"key_id": keyId,
		})
		return filcrypto.Signature{}, fmt.Errorf("Recovery ID 계산 실패")
	}

	s.logger.Debug("Recovery ID 계산 완료", map[string]interface{}{
		"key_id":      keyId,
		"recovery_id": recoveryID,
	})

	// 8. 최종 서명 생성 (R || S || V)
	signature := append(rBytes, sBytes...)
	signature = append(signature, byte(recoveryID))

	s.logger.Info("Filecoin 메시지 서명 완료", map[string]interface{}{
		"key_id":           keyId,
		"signature_length": len(signature),
	})

	return filcrypto.Signature{
		Type: filcrypto.SigTypeSecp256k1,
		Data: signature,
	}, nil
}

// calculateRecoveryID는 Recovery ID (0~3)를 계산합니다.
func (s *FilecoinKMSSigner) calculateRecoveryID(r, sBytes, hash, pubKeyBytes []byte) int {
	for v := 0; v < 4; v++ {
		sig := append(append(r, sBytes...), byte(v))

		recoveredPubKey, err := ethcrypto.SigToPub(hash, sig)
		if err != nil {
			continue
		}

		recoveredPubKeyBytes := ethcrypto.FromECDSAPub(recoveredPubKey)
		if string(recoveredPubKeyBytes) == string(pubKeyBytes) {
			return v
		}
	}
	return -1
}
