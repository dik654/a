package kms

import (
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func DescribeKey(userIndex string, walletType uint32) (string, error) {
	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(types.USER_CONTROLLER_AWS_ACCESS_KEY, types.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY, ""),
	}))
	kmsClient := kms.New(session)

	var alias string
	switch walletType {
	case 1:
		alias = fmt.Sprintf("alias/lp_user_%s", userIndex)
	case 2:
		alias = fmt.Sprintf("alias/bp_user_%s", userIndex)
	default:
		return "", fmt.Errorf("undefined wallet type")
	}
	describeKeyInput := &kms.DescribeKeyInput{
		KeyId: aws.String(alias),
	}

	result, err := kmsClient.DescribeKey(describeKeyInput)
	if err != nil {
		return "", fmt.Errorf("failed to describe key: %v", err)
	}
	keyId := aws.StringValue(result.KeyMetadata.KeyId)

	return keyId, nil
}
