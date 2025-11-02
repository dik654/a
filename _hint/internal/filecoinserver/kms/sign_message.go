package kms

import (
	"fmt"

	"github.com/KimDaeikk/fm-go-rpc/types"
	"github.com/KimDaeikk/fm-go-rpc/utils"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/minio/blake2b-simd"
)

func SignMessage(credentialTypes uint8, keyId string, message types.Message, messageCID []byte) (types.SignedMessage, error) {
	var accessKey string
	var secretKey string
	switch credentialTypes {
	case 0:
		accessKey = types.USER_CONTROLLER_AWS_ACCESS_KEY
		secretKey = types.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY
	case 1:
		accessKey = types.SUB_AWS_ACCESS_KEY
		secretKey = types.SUB_AWS_SECRET_ACCESS_KEY
	case 2:
		accessKey = types.MAIN_AWS_ACCESS_KEY
		secretKey = types.MAIN_AWS_SECRET_ACCESS_KEY
	}

	session := session.Must(session.NewSession(&aws.Config{
		Region:      aws.String("ap-northeast-2"),
		Credentials: credentials.NewStaticCredentials(accessKey, secretKey, ""),
	}))

	kmsClient := kms.New(session)

	hashedMessage := blake2b.Sum256(messageCID)

	signature, err := utils.SignWithKMS(kmsClient, keyId, hashedMessage)
	if err != nil {
		return types.SignedMessage{}, fmt.Errorf("Error signing with KMS: %v", err)
	}

	signedMsg := types.SignedMessage{
		Message:   message,
		Signature: signature,
	}

	// b, _ := json.MarshalIndent(signedMsg, " ", " ")
	// fmt.Printf("Signed message: %+v\n", string(b))

	return signedMsg, nil
}
