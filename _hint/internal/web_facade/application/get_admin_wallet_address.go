package application

import (
	"fm-go-rpc/internal/kms/services/awskms"
	"fm-go-rpc/types"
	"fmt"

	"github.com/aws/aws-sdk-go/service/kms"
)

func GetAdminWalletAddress() {
	accessKey := types.MAIN_AWS_ACCESS_KEY
	secretKey := types.MAIN_AWS_SECRET_ACCESS_KEY
	kmsSession := awskms.GetAwsSession(accessKey, secretKey)
	kmsClient := kms.New(kmsSession)
	mainPublicKey, err := awskms.GetPublicKey(kmsClient, types.MAIN_AWS_KEY_ID)
	fmt.Println(err)
	if err != nil {
		return
	}
	mainAddress, err := awskms.GetEthereumAddress(mainPublicKey)
	fmt.Println(err)
	if err != nil {
		return
	}
	fmt.Println(mainAddress)

	accessKey = types.SUB_AWS_ACCESS_KEY
	secretKey = types.SUB_AWS_SECRET_ACCESS_KEY
	kmsSession = awskms.GetAwsSession(accessKey, secretKey)
	kmsClient = kms.New(kmsSession)
	subPublicKey, err := awskms.GetPublicKey(kmsClient, types.SUB_AWS_KEY_ID)
	if err != nil {
		return
	}
	subAddress, err := awskms.GetEthereumAddress(subPublicKey)
	fmt.Println(err)
	if err != nil {
		return
	}
	fmt.Println(subAddress)

}
