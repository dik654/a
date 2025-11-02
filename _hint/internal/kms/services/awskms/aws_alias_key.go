package awskms

import (
	"fmt"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func AliasKey(keyId string, userIndex string, walletType string) error {
	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(types.USER_CONTROLLER_AWS_ACCESS_KEY, types.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY, ""),
		// Endpoint:    aws.String("https://vpce-0054f789e5555f8ac-2jnsu4hi.kms.ap-northeast-2.vpce.amazonaws.com"),
		Endpoint: aws.String("https://kms.ap-northeast-2.amazonaws.com"),
	}))
	kmsClient := kms.New(session)

	var alias string
	switch walletType {
	case "deposit":
		alias = fmt.Sprintf("alias/deposit_user_%s", userIndex)
	case "repay":
		alias = fmt.Sprintf("alias/repay_user_%s", userIndex)
	default:
		return errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("kms services: undefined wallet type"))
	}

	createAliasInput := &kms.CreateAliasInput{
		AliasName:   aws.String(alias),
		TargetKeyId: aws.String(keyId),
	}

	_, err := kmsClient.CreateAlias(createAliasInput)
	if err != nil {
		return errs.Wrap(errs.ErrInternal, fmt.Errorf("kms services: error alias key: %v", err))
	}

	return nil
}
