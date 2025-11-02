package kms

import (
	"context"
	"encoding/asn1"
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"

	"new-fm-go-rpc/internal/app/config"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// UserWalletService는 사용자 지갑 관련 KMS 작업을 처리하는 서비스입니다.
type UserWalletService struct {
	config     *config.UserKMSConfig
	logger     logger.Logger
	kmsService *kms.KMS
}

// NewUserWalletService는 새로운 UserWalletService를 생성합니다.
func NewUserWalletService(config *config.UserKMSConfig, logger logger.Logger) (*UserWalletService, error) {
	if config.AccessKey == "" || config.SecretKey == "" {
		return nil, fmt.Errorf("KMS 액세스 키 또는 시크릿 키가 설정되지 않았습니다")
	}

	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(config.AccessKey, config.SecretKey, ""),
		Endpoint:    aws.String("https://kms.ap-northeast-2.amazonaws.com"),
	})
	if err != nil {
		return nil, fmt.Errorf("AWS 세션 생성 실패: %w", err)
	}

	return &UserWalletService{
		config:     config,
		logger:     logger,
		kmsService: kms.New(sess),
	}, nil
}

// CreateKey는 새로운 KMS 키를 생성합니다.
func (s *UserWalletService) CreateKey(ctx context.Context, userUUID string) (string, error) {
	createKeyInput := &kms.CreateKeyInput{
		Description: aws.String("Key created for signing using secp256k1"),
		KeyUsage:    aws.String("SIGN_VERIFY"),
		KeySpec:     aws.String("ECC_SECG_P256K1"),
		Origin:      aws.String("AWS_KMS"),
	}

	result, err := s.kmsService.CreateKeyWithContext(ctx, createKeyInput)
	if err != nil {
		s.logger.Error("KMS 키 생성 실패", err, map[string]interface{}{
			"user_uuid": userUUID,
		})
		return "", fmt.Errorf("KMS 키 생성 실패: %w", err)
	}

	keyID := *result.KeyMetadata.KeyId

	// 정책 설정
	policy := `{
		"Version": "2012-10-17",
		"Id": "key-consolepolicy",
		"Statement": [
			{
				"Sid": "Enable ROOT Permissions",
				"Effect": "Allow",
				"Principal": {
					"AWS": "arn:aws:iam::058264374322:root"
				},
				"Action": "kms:*",
				"Resource": "*"
			},
			{
				"Sid": "DenyPolicyUpdatesForIAMUsers",
				"Effect": "Deny",
				"Principal": {
					"AWS": "*"
				},
				"Action": "kms:*",
				"Resource": "*",
				"Condition": {
					"StringNotEquals": {
						"aws:PrincipalArn": [
							"arn:aws:iam::058264374322:root",
							"arn:aws:iam::058264374322:user/filmountain_user_controller"
						]
					}
				}
			},
			{
				"Sid": "Allow use of the key",
				"Effect": "Allow",
				"Principal": {
					"AWS": "arn:aws:iam::058264374322:user/filmountain_user_controller"
				},
				"Action": [
					"kms:DescribeKey",
					"kms:GetPublicKey",
					"kms:Sign"
				],
				"Resource": "*"
			}
		]
	}`

	putKeyPolicyInput := &kms.PutKeyPolicyInput{
		KeyId:      aws.String(keyID),
		PolicyName: aws.String("default"),
		Policy:     aws.String(policy),
	}

	_, err = s.kmsService.PutKeyPolicyWithContext(ctx, putKeyPolicyInput)
	if err != nil {
		s.logger.Error("KMS 키 정책 설정 실패", err, map[string]interface{}{
			"key_id":    keyID,
			"user_uuid": userUUID,
		})
		return "", fmt.Errorf("KMS 키 정책 설정 실패: %w", err)
	}

	// Alias 생성
	alias := fmt.Sprintf("alias/user_%s", userUUID)
	createAliasInput := &kms.CreateAliasInput{
		AliasName:   aws.String(alias),
		TargetKeyId: aws.String(keyID),
	}

	_, err = s.kmsService.CreateAliasWithContext(ctx, createAliasInput)
	if err != nil {
		if awsErr, ok := err.(awserr.Error); ok && awsErr.Code() != kms.ErrCodeAlreadyExistsException {
			s.logger.Error("KMS 키 Alias 생성 실패", err, map[string]interface{}{
				"key_id": keyID,
				"alias":  alias,
			})
			return "", fmt.Errorf("KMS 키 Alias 생성 실패: %w", err)
		}
	}

	s.logger.Info("KMS 키 생성 완료", map[string]interface{}{
		"key_id":    keyID,
		"user_uuid": userUUID,
		"alias":     alias,
	})

	return keyID, nil
}

// GetKeyIDByAlias는 Alias로 Key ID를 조회합니다.
func (s *UserWalletService) GetKeyIDByAlias(ctx context.Context, userUUID string) (string, error) {
	alias := fmt.Sprintf("alias/user_%s", userUUID)
	describeKeyInput := &kms.DescribeKeyInput{
		KeyId: aws.String(alias),
	}

	result, err := s.kmsService.DescribeKeyWithContext(ctx, describeKeyInput)
	if err != nil {
		if awsErr, ok := err.(awserr.Error); ok && awsErr.Code() == kms.ErrCodeNotFoundException {
			return "", nil
		}
		s.logger.Error("KMS 키 조회 실패", err, map[string]interface{}{
			"alias": alias,
		})
		return "", fmt.Errorf("KMS 키 조회 실패: %w", err)
	}

	return *result.KeyMetadata.KeyId, nil
}

// GetPublicKey는 KMS 키의 공개 키를 조회합니다.
func (s *UserWalletService) GetPublicKey(ctx context.Context, keyID string) ([]byte, error) {
	input := &kms.GetPublicKeyInput{
		KeyId: aws.String(keyID),
	}

	result, err := s.kmsService.GetPublicKeyWithContext(ctx, input)
	if err != nil {
		s.logger.Error("공개 키 조회 실패", err, map[string]interface{}{
			"key_id": keyID,
		})
		return nil, fmt.Errorf("공개 키 조회 실패: %w", err)
	}

	// ASN.1 데이터 디코딩
	type PublicKeyInfo struct {
		Algorithm struct {
			Algorithm  asn1.ObjectIdentifier
			Parameters asn1.RawValue `asn1:"optional"`
		}
		PublicKey asn1.BitString
	}

	var pubKeyInfo PublicKeyInfo
	_, err = asn1.Unmarshal(result.PublicKey, &pubKeyInfo)
	if err != nil {
		s.logger.Error("ASN.1 공개 키 디코딩 실패", err, map[string]interface{}{
			"key_id": keyID,
		})
		return nil, fmt.Errorf("ASN.1 공개 키 디코딩 실패: %w", err)
	}

	return pubKeyInfo.PublicKey.Bytes, nil
}

// GetEthereumAddress는 공개 키에서 Ethereum 주소를 생성합니다.
func (s *UserWalletService) GetEthereumAddress(ctx context.Context, keyID string) (string, error) {
	pubKeyBytes, err := s.GetPublicKey(ctx, keyID)
	if err != nil {
		return "", err
	}

	return getEthereumAddressFromPublicKey(pubKeyBytes)
}

// GetFilecoinAddress는 공개 키에서 Filecoin 주소를 생성합니다.
func (s *UserWalletService) GetFilecoinAddress(ctx context.Context, keyID string) (string, error) {
	pubKeyBytes, err := s.GetPublicKey(ctx, keyID)
	if err != nil {
		return "", err
	}

	return getFilecoinAddressFromPublicKey(pubKeyBytes)
}
