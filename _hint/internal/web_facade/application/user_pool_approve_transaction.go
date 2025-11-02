package application

import (
	"context"
	"fm-go-rpc/internal/errs"
	ethereum_application "fm-go-rpc/internal/chains/ethereum/application"
	filecoin_application "fm-go-rpc/internal/chains/filecoin/application"
	"fmt"
)

func UserPoolApproveTransaction(ctx context.Context, network, currency, txId string) (string, error) {
	var txMessage string
	var err error
	switch network {
	case "ETH":
		txMessage, err = ethereum_application.UserPoolApproveTransaction(ctx, network, currency, txId)
		if err != nil {
			return "", err
		}
	case "FIL":
		txMessage, err = filecoin_application.UserPoolApproveTransaction(ctx, network, currency, txId)
		if err != nil {
			return "", err
		}
	default:
		return "", errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("not supported network"))
	}
	return txMessage, nil
}
