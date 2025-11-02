package kms

import (
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
)

func DeleteKey(keyId string) (bool, error) {
	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(types.SUB_AWS_ACCESS_KEY, types.SUB_AWS_SECRET_ACCESS_KEY, ""),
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
