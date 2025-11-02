package kms

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/crypto/secp256k1"
	"github.com/filecoin-project/go-address"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// UserKMSClient는 사용자용 KMS 클라이언트입니다.
type UserKMSClient struct {
	kmsService *kms.KMS
	keyId      string
	logger     logger.Logger
}

// NewUserKMSClient는 새로운 사용자용 KMS 클라이언트를 생성합니다.
func NewUserKMSClient(config *config.UserKMSConfig, logger logger.Logger) (*UserKMSClient, error) {
	if config.AccessKey == "" || config.SecretKey == "" {
		return nil, fmt.Errorf("KMS 액세스 키 또는 시크릿 키가 설정되지 않았습니다")
	}
	if config.KeyId == "" {
		return nil, fmt.Errorf("KMS 키 ID가 설정되지 않았습니다")
	}

	// AWS 세션 생성
	sess, err := session.NewSession(&aws.Config{
		Region: aws.String(config.Region),
		Credentials: credentials.NewStaticCredentials(
			config.AccessKey,
			config.SecretKey,
			"",
		),
	})
	if err != nil {
		return nil, fmt.Errorf("AWS 세션 생성 실패: %w", err)
	}

	// KMS 서비스 생성
	kmsService := kms.New(sess)

	return &UserKMSClient{
		kmsService: kmsService,
		keyId:      config.KeyId,
		logger:     logger,
	}, nil
}

// SignFilecoinMessage는 Filecoin 메시지를 서명합니다.
func (c *UserKMSClient) SignFilecoinMessage(ctx context.Context, message []byte) ([]byte, error) {
	// 메시지 해시 계산
	hash := sha256.Sum256(message)

	// KMS로 서명 요청
	input := &kms.SignInput{
		KeyId:            aws.String(c.keyId),
		Message:          hash[:],
		MessageType:      aws.String("DIGEST"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}

	result, err := c.kmsService.SignWithContext(ctx, input)
	if err != nil {
		c.logger.Error("Filecoin 메시지 서명 실패", err, map[string]interface{}{
			"key_id":         c.keyId,
			"message_length": len(message),
		})
		return nil, fmt.Errorf("Filecoin 메시지 서명 실패: %w", err)
	}

	// ASN.1 서명 디코딩
	var ecdsaSig ECDSASignature
	_, err = asn1.Unmarshal(result.Signature, &ecdsaSig)
	if err != nil {
		c.logger.Error("ASN.1 서명 디코딩 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("ASN.1 서명 디코딩 실패: %w", err)
	}

	// "low s" 형식으로 s 값을 조정
	if ecdsaSig.S.Cmp(new(big.Int).Div(secp256k1N, big.NewInt(2))) > 0 {
		ecdsaSig.S.Sub(secp256k1N, ecdsaSig.S)
	}

	// R, S 값을 32바이트로 패딩
	rBytes := ecdsaSig.R.FillBytes(make([]byte, 32))
	sBytes := ecdsaSig.S.FillBytes(make([]byte, 32))

	// 공개 키 조회
	pubKeyBytes, err := c.getPublicKeyBytes(ctx)
	if err != nil {
		return nil, fmt.Errorf("공개 키 조회 실패: %w", err)
	}

	// recovery id 계산
	recoveryID := c.calculateFilecoinRecoveryID(rBytes, sBytes, hash[:], pubKeyBytes)
	if recoveryID == -1 {
		c.logger.Error("Filecoin recovery ID 계산 실패", nil, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("Filecoin recovery ID 계산 실패")
	}

	// R | S | V 형식으로 서명 구성
	signature := append(rBytes, sBytes...)
	signature = append(signature, byte(recoveryID))

	c.logger.Info("Filecoin 메시지 서명 완료", map[string]interface{}{
		"key_id":         c.keyId,
		"message_length": len(message),
		"recovery_id":    recoveryID,
	})

	return signature, nil
}

// SignEthereumTransaction은 Ethereum 트랜잭션을 서명합니다.
func (c *UserKMSClient) SignEthereumTransaction(ctx context.Context, txHash []byte) ([]byte, error) {
	// KMS로 서명 요청
	input := &kms.SignInput{
		KeyId:            aws.String(c.keyId),
		Message:          txHash,
		MessageType:      aws.String("DIGEST"),
		SigningAlgorithm: aws.String("ECDSA_SHA_256"),
	}

	result, err := c.kmsService.SignWithContext(ctx, input)
	if err != nil {
		c.logger.Error("Ethereum 트랜잭션 서명 실패", err, map[string]interface{}{
			"key_id":  c.keyId,
			"tx_hash": hex.EncodeToString(txHash),
		})
		return nil, fmt.Errorf("Ethereum 트랜잭션 서명 실패: %w", err)
	}

	// ASN.1 서명 디코딩
	var ecdsaSig ECDSASignature
	_, err = asn1.Unmarshal(result.Signature, &ecdsaSig)
	if err != nil {
		c.logger.Error("ASN.1 서명 디코딩 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("ASN.1 서명 디코딩 실패: %w", err)
	}

	// "low s" 형식으로 s 값을 조정
	if ecdsaSig.S.Cmp(new(big.Int).Rsh(crypto.S256().Params().N, 1)) > 0 {
		ecdsaSig.S.Sub(crypto.S256().Params().N, ecdsaSig.S)
	}

	// R, S 값을 32바이트로 패딩
	rBytes := ecdsaSig.R.FillBytes(make([]byte, 32))
	sBytes := ecdsaSig.S.FillBytes(make([]byte, 32))
	sigBytes := append(rBytes, sBytes...)

	// 공개 키 조회
	pubKeyBytes, err := c.getPublicKeyBytes(ctx)
	if err != nil {
		return nil, fmt.Errorf("공개 키 조회 실패: %w", err)
	}

	// recovery id 계산
	recoveryID := c.calculateEthereumRecoveryID(rBytes, sBytes, txHash, pubKeyBytes)
	if recoveryID == -1 {
		c.logger.Error("Ethereum recovery ID 계산 실패", nil, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("Ethereum recovery ID 계산 실패")
	}

	// V = recoveryID (0 or 1) → go-ethereum이 EIP-155로 내부에서 다시 계산해줌
	finalSig := append(sigBytes, byte(recoveryID)) // 정확히 65 bytes

	c.logger.Info("Ethereum 트랜잭션 서명 완료", map[string]interface{}{
		"key_id":      c.keyId,
		"tx_hash":     hex.EncodeToString(txHash),
		"recovery_id": recoveryID,
	})

	return finalSig, nil
}

// GetPublicKey는 공개 키를 조회합니다.
func (c *UserKMSClient) GetPublicKey(ctx context.Context) (*ecdsa.PublicKey, error) {
	input := &kms.GetPublicKeyInput{
		KeyId: aws.String(c.keyId),
	}

	result, err := c.kmsService.GetPublicKeyWithContext(ctx, input)
	if err != nil {
		c.logger.Error("공개 키 조회 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("공개 키 조회 실패: %w", err)
	}

	// DER 형식의 공개 키를 파싱
	publicKey, err := crypto.UnmarshalPubkey(result.PublicKey)
	if err != nil {
		c.logger.Error("공개 키 파싱 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("공개 키 파싱 실패: %w", err)
	}

	c.logger.Info("공개 키 조회 완료", map[string]interface{}{
		"key_id": c.keyId,
	})

	return publicKey, nil
}

// getPublicKeyBytes는 공개 키 바이트를 조회합니다.
func (c *UserKMSClient) getPublicKeyBytes(ctx context.Context) ([]byte, error) {
	input := &kms.GetPublicKeyInput{
		KeyId: aws.String(c.keyId),
	}

	result, err := c.kmsService.GetPublicKeyWithContext(ctx, input)
	if err != nil {
		c.logger.Error("공개 키 조회 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("공개 키 조회 실패: %w", err)
	}

	// ASN.1 데이터 디코딩
	var pubKeyInfo PublicKeyInfo
	_, err = asn1.Unmarshal(result.PublicKey, &pubKeyInfo)
	if err != nil {
		c.logger.Error("ASN.1 공개 키 디코딩 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return nil, fmt.Errorf("ASN.1 공개 키 디코딩 실패: %w", err)
	}

	return pubKeyInfo.PublicKey.Bytes, nil
}

// calculateFilecoinRecoveryID는 Filecoin용 recovery ID를 계산합니다.
func (c *UserKMSClient) calculateFilecoinRecoveryID(r []byte, s []byte, hash []byte, pubKeyBytes []byte) int {
	for v := 0; v < 4; v++ {
		pubkey, err := secp256k1.RecoverPubkey(hash, append(r, append(s, byte(v))...))
		if err != nil {
			continue
		}
		if bytes.Equal(pubkey, pubKeyBytes) {
			return v
		}
	}
	return -1 // 복구 ID를 찾지 못한 경우
}

// calculateEthereumRecoveryID는 Ethereum용 recovery ID를 계산합니다.
func (c *UserKMSClient) calculateEthereumRecoveryID(r []byte, s []byte, hash []byte, pubKeyBytes []byte) int {
	for v := 0; v < 4; v++ {
		pubkey, err := crypto.SigToPub(hash, append(r, append(s, byte(v))...))
		if err != nil {
			continue
		}
		if string(crypto.FromECDSAPub(pubkey)) == string(pubKeyBytes) {
			return v
		}
	}
	return -1
}

// GetFilecoinPublicKey는 Filecoin용 공개 키를 조회합니다.
func (c *UserKMSClient) GetFilecoinPublicKey(ctx context.Context) ([]byte, error) {
	// 공개 키 바이트 조회 (hint 디렉터리 방식 사용)
	pubKeyBytes, err := c.getPublicKeyBytes(ctx)
	if err != nil {
		return nil, fmt.Errorf("공개 키 조회 실패: %w", err)
	}

	c.logger.Info("Filecoin 공개 키 조회 완료", map[string]interface{}{
		"key_id": c.keyId,
	})

	return pubKeyBytes, nil
}

// GetEthereumAddress는 Ethereum 주소를 조회합니다.
func (c *UserKMSClient) GetEthereumAddress(ctx context.Context) (common.Address, error) {
	publicKey, err := c.GetPublicKey(ctx)
	if err != nil {
		return common.Address{}, err
	}

	// 공개 키에서 Ethereum 주소 생성
	address := crypto.PubkeyToAddress(*publicKey)

	c.logger.Info("Ethereum 주소 조회 완료", map[string]interface{}{
		"key_id":  c.keyId,
		"address": address.Hex(),
	})

	return address, nil
}

// GetFilecoinAddress는 Filecoin 주소를 조회합니다.
func (c *UserKMSClient) GetFilecoinAddress(ctx context.Context) (string, error) {
	// 공개 키 바이트 조회
	pubKeyBytes, err := c.getPublicKeyBytes(ctx)
	if err != nil {
		return "", fmt.Errorf("공개 키 조회 실패: %w", err)
	}

	// Filecoin f1 주소 생성 (hint 디렉터리 방식 사용)
	addr, err := address.NewSecp256k1Address(pubKeyBytes)
	if err != nil {
		c.logger.Error("Filecoin 주소 생성 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return "", fmt.Errorf("Filecoin 주소 생성 실패: %w", err)
	}

	c.logger.Info("Filecoin 주소 조회 완료", map[string]interface{}{
		"key_id":  c.keyId,
		"address": addr.String(),
	})

	return addr.String(), nil
}

// VerifySignature는 서명을 검증합니다.
func (c *UserKMSClient) VerifySignature(ctx context.Context, message []byte, signature []byte) (bool, error) {
	publicKey, err := c.GetPublicKey(ctx)
	if err != nil {
		return false, err
	}

	// 메시지 해시 계산
	hash := sha256.Sum256(message)

	// 서명 검증
	return crypto.VerifySignature(
		crypto.FromECDSAPub(publicKey),
		hash[:],
		signature,
	), nil
}

// HealthCheck는 KMS 연결 상태를 확인합니다.
func (c *UserKMSClient) HealthCheck(ctx context.Context) error {
	// 간단한 메시지로 서명 테스트
	testMessage := []byte("health_check")
	_, err := c.SignFilecoinMessage(ctx, testMessage)
	if err != nil {
		c.logger.Error("KMS 헬스체크 실패", err, map[string]interface{}{
			"key_id": c.keyId,
		})
		return fmt.Errorf("KMS 헬스체크 실패: %w", err)
	}

	c.logger.Info("KMS 헬스체크 완료", map[string]interface{}{
		"key_id": c.keyId,
	})

	return nil
}

// GetKeyId는 키 ID를 반환합니다.
func (c *UserKMSClient) GetKeyId() string {
	return c.keyId
}

// Close는 KMS 클라이언트를 종료합니다.
func (c *UserKMSClient) Close() error {
	// AWS KMS 클라이언트는 별도의 종료 작업이 필요하지 않음
	c.logger.Info("KMS 클라이언트 종료", map[string]interface{}{
		"key_id": c.keyId,
	})
	return nil
}
