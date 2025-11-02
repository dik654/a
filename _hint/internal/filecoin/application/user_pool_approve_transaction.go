package application

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/internal/chains/filecoin/blockchain"
	kms_application "fm-go-rpc/internal/kms/application"
	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
	supported_assets_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	"fmt"

	hot_msig_blockchain "fm-go-rpc/internal/chains/filecoin/blockchain/hot_multisig"

	internaltypes "fm-go-rpc/types"
)

func UserPoolApproveTransaction(ctx context.Context, network, currency, txId string) (string, error) {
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

	msg, msgCID, err := hot_msig_blockchain.MSigMainApprove(ctx, companyMsigInfo.HotMsigAddress, txId)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to create multisig approve transaction: %v", err))
	}

	signedMessage, err := kms_application.SignMessageFilecoin(ctx, "main", internaltypes.MAIN_AWS_KEY_ID, msg, msgCID)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to sign transaction with AWS KMS: %v", err))
	}
	txCID, err := blockchain.MpoolPush(ctx, signedMessage)
	if err != nil {
		return "", errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to send transaction: %v", err))
	}
	return txCID, nil
}
