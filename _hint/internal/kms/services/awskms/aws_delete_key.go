package awskms

import (
	"fmt"

	"fm-go-rpc/types"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func DeleteKey(keyId string) (bool, error) {
	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(types.SUB_AWS_ACCESS_KEY, types.SUB_AWS_SECRET_ACCESS_KEY, ""),
		// Endpoint:    aws.String("https://vpce-0054f789e5555f8ac-2jnsu4hi.kms.ap-northeast-2.vpce.amazonaws.com"),
		Endpoint: aws.String("https://kms.ap-northeast-2.amazonaws.com"),
	}))
	kmsClient := kms.New(session)

	keyDeletionInput := &kms.ScheduleKeyDeletionInput{
		KeyId:               aws.String(keyId),
		PendingWindowInDays: aws.Int64(7),
	}

	_, err := kmsClient.ScheduleKeyDeletion(keyDeletionInput)
	if err != nil {
		return false, fmt.Errorf("error scheduling key deletion: %v", err)
	}

	return true, nil
}
