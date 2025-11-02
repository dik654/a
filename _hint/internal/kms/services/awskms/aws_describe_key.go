package awskms

import (
	"fmt"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/types"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func DescribeKey(userUuid, walletType string) (string, error) {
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
		alias = fmt.Sprintf("alias/deposit_user_%s", userUuid)
	case "repay":
		alias = fmt.Sprintf("alias/repay_user_%s", userUuid)
	default:
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("kms services: undefined wallet type"))
	}
	describeKeyInput := &kms.DescribeKeyInput{
		KeyId: aws.String(alias),
	}

	result, err := kmsClient.DescribeKey(describeKeyInput)
	if err != nil {
		if awsErr, ok := err.(awserr.Error); ok {
			switch awsErr.Code() {
			case kms.ErrCodeNotFoundException:
				return "", nil
			default:
				return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("kms services: KMS DescribeKey failed: %v", awsErr.Message()))
			}
		}
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("kms service: unknown error: %v", err))
	}
	keyId := aws.StringValue(result.KeyMetadata.KeyId)

	return keyId, nil
}
