package kms

import (
	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func GetPublicKey(keyId string) ([]byte, error) {
	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(types.USER_CONTROLLER_AWS_ACCESS_KEY, types.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY, ""),
	}))
	kmsClient := kms.New(session)

	getPublicKeyInput := &kms.GetPublicKeyInput{
		KeyId: aws.String(keyId),
	}

	result, err := kmsClient.GetPublicKey(getPublicKeyInput)
	if err != nil {
		return nil, err
	}

	return result.PublicKey, nil
}
