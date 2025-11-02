package application

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/chains/ethereum/blockchain"
	"fm-go-rpc/internal/kms/services/awskms"
	"fmt"
	"math/big"

	hot_msig_blockchain "fm-go-rpc/internal/chains/ethereum/blockchain/hot_multisig"
	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	internaltypes "fm-go-rpc/types"

	"github.com/aws/aws-sdk-go/service/kms"
	"github.com/ethereum/go-ethereum/core/types"
)

func UserPoolProposeTransaction(ctx context.Context, network, currency, toAddress, amount string) (string, error) {
	supportedAsset, err := supported_assets_repository.GetSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", err
	}
	if !supportedAsset.IsEnabled {
		return "", fmt.Errorf("not supported asset")
	}
	var tx *types.Transaction

	companyMsigInfo, err := company_msig_info_repository.GetCompanyMsigInfoByNetwork(ctx, network)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum application: failed to get company multisig info for network %s: %v", network, err))
	}
	if network != currency {
		// erc20 처리
		tx, err = hot_msig_blockchain.MsigProposeSendErc20(ctx, supportedAsset.TokenAddress, companyMsigInfo.HotMsigAddress, toAddress, amount)
		if err != nil {
			return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum application: failed to propose ERC20 transaction: %v", err))
		}
	} else {
		// native token 처리
		tx, err = hot_msig_blockchain.MsigProposeJustSend(ctx, companyMsigInfo.HotMsigAddress, toAddress, amount)
		if err != nil {
			return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum application: failed to propose native token transaction: %v", err))
		}
	}

	accessKey := internaltypes.SUB_AWS_ACCESS_KEY
	secretKey := internaltypes.SUB_AWS_SECRET_ACCESS_KEY
	kmsSession := awskms.GetAwsSession(accessKey, secretKey)
	kmsClient := kms.New(kmsSession)
	signedTx, err := awskms.AwsKmsSignEthereum(ctx, kmsClient, internaltypes.SUB_AWS_KEY_ID, tx, big.NewInt(companyMsigInfo.ChainId))
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum application: failed to sign transaction with AWS KMS: %v", err))
	}
	tx, err = blockchain.SendTx(ctx, signedTx)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum application: failed to send transaction: %v", err))
	}
	return tx.Hash().Hex(), nil
}
