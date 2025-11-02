package application

import (
	"math/big"

	"fm-go-rpc/internal/kms/services/awskms"
	internaltypes "fm-go-rpc/types"
	"fm-go-rpc/utils"

	"github.com/aws/aws-sdk-go/service/kms"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

func SignMessageEthereum(credentialType string, keyId string, tx *ethtypes.Transaction, chainID *big.Int) (*ethtypes.Transaction, error) {
	var accessKey string
	var secretKey string
	switch credentialType {
	case "user":
		accessKey = internaltypes.USER_CONTROLLER_AWS_ACCESS_KEY
		secretKey = internaltypes.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY
	case "sub":
		accessKey = internaltypes.SUB_AWS_ACCESS_KEY
		secretKey = internaltypes.SUB_AWS_SECRET_ACCESS_KEY
	case "main":
		accessKey = internaltypes.MAIN_AWS_ACCESS_KEY
		secretKey = internaltypes.MAIN_AWS_SECRET_ACCESS_KEY
	}

	session := awskms.GetAwsSession(accessKey, secretKey)

	kmsClient := kms.New(session)

	chainId, err := utils.StrToBigInt(internaltypes.ETHEREUM_CHAIN_ID)
	if err != nil {
		return nil, err
	}

	txObject, err := awskms.AwsKmsSignEthereum(kmsClient, keyId, tx, chainId)
	if err != nil {
		return nil, err
	}

	return txObject, nil
}
