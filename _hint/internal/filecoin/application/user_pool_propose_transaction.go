package application

import (
	"context"
	"encoding/base64"
	"fm-go-rpc/internal/chains/filecoin/blockchain"
	hot_msig_blockchain "fm-go-rpc/internal/chains/filecoin/blockchain/hot_multisig"
	kms_application "fm-go-rpc/internal/kms/application"
	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	internaltypes "fm-go-rpc/types"
	"fmt"

	lotuschaintypes "github.com/filecoin-project/lotus/chain/types"
)

func UserPoolProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (string, error) {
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

	var msg lotuschaintypes.Message
	var msgCID []byte
	if network != currency {
		// erc20 처리
	} else {
		// native token 처리
		msg, msgCID, err = hot_msig_blockchain.MSigProposeJustSend(network, companyMsigInfo.ColdMsigAddress, toAddress, amount)
		if err != nil {
			return "", err
		}
	}
	fmt.Printf("%+v\n", msg)
	fmt.Printf("msg cid: %+v\n", msgCID)
	signedMessage, err := kms_application.SignMessageFilecoin(ctx, "sub", internaltypes.SUB_AWS_KEY_ID, msg, msgCID)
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
