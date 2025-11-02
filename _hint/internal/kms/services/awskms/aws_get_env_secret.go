package awskms

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"fm-go-rpc/types"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type EnvSecret struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	DBname   string `json:"dbname"`
}

func GetEnvSecret(secretName string) (EnvSecret, error) {
	err := os.Setenv("AWS_ACCESS_KEY_ID", types.AWS_ENV_ACCESS_KEY_ID)
	if err != nil {
		return EnvSecret{}, fmt.Errorf("fail to unset env: %v", err)
	}
	err = os.Setenv("AWS_SECRET_ACCESS_KEY", types.AWS_ENV_SECRET_ACCESS_KEY)
	if err != nil {
		return EnvSecret{}, fmt.Errorf("fail to unset env %v", err)
	}

	ctx := context.Background()

	// Secrets Manager 전용 사용자 정의 EndpointResolver 생성
	customResolver := secretsmanager.EndpointResolverFunc(
		func(region string, options secretsmanager.EndpointResolverOptions) (aws.Endpoint, error) {
			if region == "ap-northeast-2" {
				return aws.Endpoint{
					// URL:           "https://vpce-00769ef78c27883c6-5zg2qlaj.secretsmanager.ap-northeast-2.vpce.amazonaws.com", // 사용자 정의 엔드포인트 URL
					URL:           "https://secretsmanager.ap-northeast-2.amazonaws.com",
					SigningRegion: "ap-northeast-2", // 서명 리전
				}, nil
			}
			// 기본 엔드포인트로 fallback
			return aws.Endpoint{}, &aws.EndpointNotFoundError{}
		},
	)

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("ap-northeast-2"))
	if err != nil {
		return EnvSecret{}, fmt.Errorf("unable to load SDK config: %v", err)
	}

	// Secrets Manager 클라이언트 생성 (EndpointResolverV2 사용)
	secretsClient := secretsmanager.New(secretsmanager.Options{
		Credentials:      cfg.Credentials,
		Region:           cfg.Region,
		EndpointResolver: customResolver, // 사용자 정의 Resolver
	})

	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
	}

	// Secret 가져오기
	result, err := secretsClient.GetSecretValue(ctx, input)
	if err != nil {
		return EnvSecret{}, fmt.Errorf("unable to retrieve secret: %v", err)
	}

	err = os.Unsetenv("AWS_ENV_ACCESS_KEY_ID")
	if err != nil {
		return EnvSecret{}, fmt.Errorf("fail to unset env: %v", err)
	}
	err = os.Unsetenv("AWS_ENV_SECRET_ACCESS_KEY")
	if err != nil {
		return EnvSecret{}, fmt.Errorf("fail to unset env %v", err)
	}

	var secret EnvSecret
	err = json.Unmarshal([]byte(*result.SecretString), &secret)
	if err != nil {
		return EnvSecret{}, fmt.Errorf("unable to decode secret: %v", err)
	}

	return secret, nil
}
