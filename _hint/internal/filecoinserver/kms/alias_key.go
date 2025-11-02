package kms

import (
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func AliasKey(keyId string, userIndex string, walletType uint32) error {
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
		return fmt.Errorf("undefined wallet type")
	}

	createAliasInput := &kms.CreateAliasInput{
		AliasName:   aws.String(alias),
		TargetKeyId: aws.String(keyId),
	}

	_, err := kmsClient.CreateAlias(createAliasInput)
	if err != nil {
		return fmt.Errorf("error alias key: %v", err)
	}

	return nil
}
