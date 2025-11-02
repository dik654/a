package application

import (
	"context"
	general_blockchain "fm-go-rpc/internal/chains/ethereum/blockchain/general"
	"fm-go-rpc/internal/chains/ethereum/blockchain"
	kms_repository "fm-go-rpc/internal/kms/repository"
	"fm-go-rpc/internal/kms/services/awskms"
	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	user_wallet_address_info_repository "fm-go-rpc/internal/web_facade/repository/user_wallet_address_info"
	internaltypes "fm-go-rpc/types"
	"fmt"
	"math/big"

	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/ethereum/go-ethereum/core/types"
)

func UserPoolDepositTransaction(ctx context.Context, userUuid, network, currency, amount string) (string, error) {
	supportedAsset, err := supported_assets_repository.GetSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", err
	}
	if !supportedAsset.IsEnabled {
		return "", fmt.Errorf("not supported asset")
	}
	fromAddress, err := user_wallet_address_info_repository.GetUserWalletAddressInfo(ctx, "deposit", userUuid, network)
	if err != nil {
		return "", err
	}
	companyMsigInfo, err := company_msig_info_repository.GetCompanyMsigInfoByNetwork(ctx, network)
	if companyMsigInfo == nil || err != nil {
		return "", err
	}

	var tx *types.Transaction
	if network != currency {
		// erc20 처리
		tx, err = general_blockchain.UserSendERC20(ctx, fromAddress, supportedAsset.TokenAddress, companyMsigInfo.ColdMsigAddress, amount)
		if err != nil {
			return "", err
		}
	} else {
		// native token 처리
		tx, err = general_blockchain.UserJustSend(ctx, fromAddress, companyMsigInfo.ColdMsigAddress, amount)
		if err != nil {
			return "", err
		}
	}

	accessKey := internaltypes.USER_CONTROLLER_AWS_ACCESS_KEY
	secretKey := internaltypes.USER_CONTROLLER_AWS_SECRET_ACCESS_KEY
	kmsSession := awskms.GetAwsSession(accessKey, secretKey)
	kmsClient := kms.New(kmsSession)
	keyId, err := kms_repository.GetUserKmsKeyIdInfo(ctx, userUuid, "deposit", network)
	if err != nil {
		return "", err
	}
	signedTx, err := awskms.AwsKmsSignEthereum(ctx, kmsClient, keyId, tx, big.NewInt(companyMsigInfo.ChainId))
	if err != nil {
		return "", err
	}
	tx, err = blockchain.SendTx(ctx, signedTx)
	if err != nil {
		return "", err
	}
	return tx.Hash().Hex(), nil
}
