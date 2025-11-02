package application

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/chains/ethereum/blockchain"
	hot_msig_blockchain "fm-go-rpc/internal/chains/ethereum/blockchain/hot_multisig"
	"fm-go-rpc/internal/kms/services/awskms"
	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	internaltypes "fm-go-rpc/types"
	"fmt"
	"math/big"

	"github.com/aws/aws-sdk-go/service/kms"
)

func UserPoolRejectTransaction(ctx context.Context, network, currency, txId string) (string, error) {
	supportedAsset, err := supported_assets_repository.GetSupportedAsset(ctx, network, currency)
	if err != nil {
		return "", err
	}
	if !supportedAsset.IsEnabled {
		return "", fmt.Errorf("not supported asset")
	}
	companyMsigInfo, err := company_msig_info_repository.GetCompanyMsigInfoByNetwork(ctx, network)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum application: failed to get company multisig info for network %s: %v", network, err))
	}

	tx, err := hot_msig_blockchain.MSigCancel(txId)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to create multisig approve transaction: %v", err))
	}

	accessKey := internaltypes.MAIN_AWS_ACCESS_KEY
	secretKey := internaltypes.MAIN_AWS_SECRET_ACCESS_KEY
	kmsSession := awskms.GetAwsSession(accessKey, secretKey)
	kmsClient := kms.New(kmsSession)
	signedTx, err := awskms.AwsKmsSignEthereum(ctx, kmsClient, internaltypes.MAIN_AWS_KEY_ID, tx, big.NewInt(companyMsigInfo.ChainId))
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to sign transaction with AWS KMS: %v", err))
	}
	tx, err = blockchain.SendTx(ctx, signedTx)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to send transaction: %v", err))
	}
	return tx.Hash().Hex(), nil
}
