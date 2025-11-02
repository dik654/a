package application

import (
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/kms/services/awskms"
	internaltypes "fm-go-rpc/types"
	"fmt"

	"github.com/aws/aws-sdk-go/service/kms"
)

func GetWalletAddress(keyId, network, currency string) (string, error) {
	switch network {
	case "ETH", "FIL":
		accessKey := internaltypes.USER_CONTROLLER_AWS_ACCESS_KEY
		secretKey := internaltypes.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY
		kmsSession := awskms.GetAwsSession(accessKey, secretKey)
		kmsClient := kms.New(kmsSession)
		publicKey, err := awskms.GetPublicKey(kmsClient, keyId)
		if err != nil {
			return "", err
		}
		var address string
		switch currency {
		case "FIL":
			address, err = awskms.GetF1Address(publicKey)
			if err != nil {
				return "", err
			}
		default:
			address, err = awskms.GetEthereumAddress(publicKey)
			if err != nil {
				return "", err
			}
		}
		return address, nil
	default:
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("kms application: invalid network"))
	}
}
