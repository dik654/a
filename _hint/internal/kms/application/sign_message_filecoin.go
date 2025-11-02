package application

import (
	"fmt"

	"fm-go-rpc/internal/kms/services/awskms"
	"fm-go-rpc/types"
	lotustypes "fm-go-rpc/types/lotus"

	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/minio/blake2b-simd"
)

func SignMessageFilecoin(credentialTypes string, keyId string, message lotustypes.Message, messageCID []byte) (lotustypes.SignedMessage, error) {
	var accessKey string
	var secretKey string
	switch credentialTypes {
	case "user":
		accessKey = types.USER_CONTROLLER_AWS_ACCESS_KEY
		secretKey = types.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY
	case "sub":
		accessKey = types.SUB_AWS_ACCESS_KEY
		secretKey = types.SUB_AWS_SECRET_ACCESS_KEY
	case "main":
		accessKey = types.MAIN_AWS_ACCESS_KEY
		secretKey = types.MAIN_AWS_SECRET_ACCESS_KEY
	}

	session := awskms.GetAwsSession(accessKey, secretKey)

	kmsClient := kms.New(session)

	hashedMessage := blake2b.Sum256(messageCID)

	signature, err := awskms.AwsKmsSignWithFilecoin(kmsClient, keyId, hashedMessage)
	if err != nil {
		return lotustypes.SignedMessage{}, fmt.Errorf("kms application: error signing with KMS: %v", err)
	}

	signedMsg := lotustypes.SignedMessage{
		Message:   message,
		Signature: signature,
	}

	// b, _ := json.MarshalIndent(signedMsg, " ", " ")
	// fmt.Printf("Signed message: %+v\n", string(b))

	return signedMsg, nil
}
