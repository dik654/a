package kms

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"new-fm-go-rpc/internal/app/infrastructure/logger"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// SecretsManagerClient는 AWS Secrets Manager 클라이언트입니다.
type SecretsManagerClient struct {
	client *secretsmanager.Client
	logger logger.Logger
}

// NewSecretsManagerClient는 새로운 Secrets Manager 클라이언트를 생성합니다.
func NewSecretsManagerClient(region string, logger logger.Logger) (*SecretsManagerClient, error) {
	ctx := context.Background()

	// Secrets Manager 전용 사용자 정의 EndpointResolver 생성
	customResolver := secretsmanager.EndpointResolverFunc(
		func(region string, options secretsmanager.EndpointResolverOptions) (aws.Endpoint, error) {
			if region == "ap-northeast-2" {
				return aws.Endpoint{
					URL:           "https://secretsmanager.ap-northeast-2.amazonaws.com",
					SigningRegion: "ap-northeast-2",
				}, nil
			}
			// 기본 엔드포인트로 fallback
			return aws.Endpoint{}, &aws.EndpointNotFoundError{}
		},
	)

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %w", err)
	}

	// Secrets Manager 클라이언트 생성
	client := secretsmanager.New(secretsmanager.Options{
		Credentials:      cfg.Credentials,
		Region:           cfg.Region,
		EndpointResolver: customResolver,
	})

	return &SecretsManagerClient{
		client: client,
		logger: logger,
	}, nil
}

// IAMSecret는 IAM 시크릿 구조체입니다.
type IAMSecret struct {
	AccessKey string `json:"AWS_ACCESS_KEY_ID"`
	SecretKey string `json:"AWS_SECRET_ACCESS_KEY"`
}

// EnvSecret는 환경 시크릿 구조체입니다.
type EnvSecret struct {
	Host     string `json:"Host"`
	Port     string `json:"Port"`
	Username string `json:"Username"`
	Password string `json:"Password"`
	DBname   string `json:"DBname"`
}

// GetIAMSecret는 AWS Secrets Manager에서 IAM 시크릿을 가져옵니다.
func (c *SecretsManagerClient) GetIAMSecret(secretName string) (IAMSecret, error) {
	ctx := context.Background()

	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
	}

	// Secret 가져오기
	result, err := c.client.GetSecretValue(ctx, input)
	if err != nil {
		return IAMSecret{}, fmt.Errorf("unable to retrieve secret %s: %w", secretName, err)
	}

	var secret IAMSecret
	err = json.Unmarshal([]byte(*result.SecretString), &secret)
	if err != nil {
		return IAMSecret{}, fmt.Errorf("unable to decode secret %s: %w", secretName, err)
	}

	c.logger.Info("IAM Secret 로드 완료", map[string]interface{}{
		"secret_name": secretName,
	})

	return secret, nil
}

// GetEnvSecret는 AWS Secrets Manager에서 환경 시크릿을 가져옵니다.
func (c *SecretsManagerClient) GetEnvSecret(secretName string) (EnvSecret, error) {
	ctx := context.Background()

	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
	}

	// Secret 가져오기
	result, err := c.client.GetSecretValue(ctx, input)
	if err != nil {
		return EnvSecret{}, fmt.Errorf("unable to retrieve secret %s: %w", secretName, err)
	}

	var secret EnvSecret
	err = json.Unmarshal([]byte(*result.SecretString), &secret)
	if err != nil {
		return EnvSecret{}, fmt.Errorf("unable to decode secret %s: %w", secretName, err)
	}

	c.logger.Info("Environment Secret 로드 완료", map[string]interface{}{
		"secret_name": secretName,
	})

	return secret, nil
}

// SetEnvironmentVariables는 환경변수를 설정합니다.
func SetEnvironmentVariables(accessKey, secretKey string) error {
	if err := os.Setenv("AWS_ACCESS_KEY_ID", accessKey); err != nil {
		return fmt.Errorf("fail to set AWS_ACCESS_KEY_ID: %w", err)
	}
	if err := os.Setenv("AWS_SECRET_ACCESS_KEY", secretKey); err != nil {
		return fmt.Errorf("fail to set AWS_SECRET_ACCESS_KEY: %w", err)
	}
	return nil
}

// UnsetEnvironmentVariables는 환경변수를 해제합니다.
func UnsetEnvironmentVariables() error {
	if err := os.Unsetenv("AWS_ACCESS_KEY_ID"); err != nil {
		return fmt.Errorf("fail to unset AWS_ACCESS_KEY_ID: %w", err)
	}
	if err := os.Unsetenv("AWS_SECRET_ACCESS_KEY"); err != nil {
		return fmt.Errorf("fail to unset AWS_SECRET_ACCESS_KEY: %w", err)
	}
	return nil
}
