package kms

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go/aws"
)

type AWSSecret struct {
	AccessKey string `json:"AWS_ACCESS_KEY_ID"`
	SecretKey string `json:"AWS_SECRET_ACCESS_KEY"`
}

func GetIAMSecret(secretName string) (AWSSecret, error) {
	err := os.Setenv("AWS_ACCESS_KEY_ID", types.AWS_ACCESS_KEY_ID)
	if err != nil {
		return AWSSecret{}, fmt.Errorf("fail to unset env: %v", err)
	}
	err = os.Setenv("AWS_SECRET_ACCESS_KEY", types.AWS_SECRET_ACCESS_KEY)
	if err != nil {
		return AWSSecret{}, fmt.Errorf("fail to unset env %v", err)
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("ap-northeast-2"))
	if err != nil {
		return AWSSecret{}, fmt.Errorf("unable to load SDK config: %v", err)
	}

	secretsClient := secretsmanager.NewFromConfig(cfg)
	input := &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretName),
	}

	// Secret 가져오기
	result, err := secretsClient.GetSecretValue(ctx, input)
	if err != nil {
		return AWSSecret{}, fmt.Errorf("unable to retrieve secret: %v", err)
	}

	err = os.Unsetenv("AWS_ACCESS_KEY_ID")
	if err != nil {
		return AWSSecret{}, fmt.Errorf("fail to unset env: %v", err)
	}
	err = os.Unsetenv("AWS_SECRET_ACCESS_KEY")
	if err != nil {
		return AWSSecret{}, fmt.Errorf("fail to unset env %v", err)
	}

	var secret AWSSecret
	err = json.Unmarshal([]byte(*result.SecretString), &secret)
	if err != nil {
		return AWSSecret{}, fmt.Errorf("unable to decode secret: %v", err)
	}

	return secret, nil
}
