package application

import (
	"context"
	"encoding/base64"
	"fm-go-rpc/internal/chains/filecoin/blockchain"
	general_blockchain "fm-go-rpc/internal/chains/filecoin/blockchain/general"
	kms_application "fm-go-rpc/internal/kms/application"
	kms_repository "fm-go-rpc/internal/kms/repository"
	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	user_wallet_address_info_repository "fm-go-rpc/internal/web_facade/repository/user_wallet_address_info"
	"fmt"

	lotuschaintypes "github.com/filecoin-project/lotus/chain/types"
)

func UserPoolDepositTransaction(ctx context.Context, userUuid, network, currency, amount string) (string, error) {
	supportedAsset, err := supported_assets_repository.GetSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", err
	}
	if !supportedAsset.IsEnabled {
		return "", fmt.Errorf("not supported asset")
	}
	companyMsigInfo, err := company_msig_info_repository.GetCompanyMsigInfoByNetwork(ctx, network)
	if err != nil {
		return "", err
	}
	fmt.Println(companyMsigInfo)
	fromAddress, err := user_wallet_address_info_repository.GetUserWalletAddressInfo(ctx, "deposit", userUuid, network)
	if err != nil {
		return "", err
	}

	var msg lotuschaintypes.Message
	var msgCID []byte
	if network != currency {
		// erc20 처리
	} else {
		// native token 처리
		msg, msgCID, err = general_blockchain.JustSendMessage(1, fromAddress, companyMsigInfo.ColdMsigAddress, amount)
		if err != nil {
			return "", err
		}
	}

	keyId, err := kms_repository.GetUserKmsKeyIdInfo(ctx, userUuid, "deposit", network)
	if err != nil {
		return "", err
	}
	fmt.Printf("%+v\n", keyId)
	kms_application.GetWalletAddress(keyId, network, currency)
	fmt.Printf("%+v\n", msg)
	signedMessage, err := kms_application.SignMessageFilecoin(ctx, "user", keyId, msg, msgCID)
	if err != nil {
		return "", err
	}

	fmt.Printf("signed message: %+v\n", signedMessage)
	encodedSignature := base64.StdEncoding.EncodeToString(signedMessage.Signature.Data)
	fmt.Printf("%+v\n", encodedSignature)
	txCID, err := blockchain.MpoolPush(ctx, signedMessage)
	if err != nil {
		return "", err
	}

	return txCID, nil
}
