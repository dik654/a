package blockchain

import (
	"context"
	"fm-go-rpc/internal/errs"
	"fm-go-rpc/pkg/jsonabi"
	"fmt"
	"math/big"
	"strings"

	internaltypes "fm-go-rpc/types"
	geth_internaltypes "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func MSigCancel(txIndexStr string) (*types.Transaction, error) {
	ctx := context.Background()
	contractAddress := common.HexToAddress(internaltypes.ETH_HOT_MSIG_ADDRESS)
	fromAddress := common.HexToAddress(internaltypes.MAIN_AWS_ETH_ADDRESS)
	parsedABI, err := abi.JSON(strings.NewReader(string(jsonabi.TokenMultisigABI)))
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to parse abi: %v", err))
	}

	txIndex, ok := new(big.Int).SetString(txIndexStr, 10)
	if !ok {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: invalid amount string: %s", txIndexStr))
	}
	inputData, err := parsedABI.Pack("rejectTransaction", txIndex)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to abi packing: %v", err))
	}

	nonce, err := geth_internaltypes.EthClient.PendingNonceAt(ctx, fromAddress) // Replace with actual address
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to get nonce: %v", err))
	}

	gasPrice, err := geth_internaltypes.EthClient.SuggestGasPrice(ctx)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to suggest gas price: %v", err))
	}

	estimatedGas, err := geth_internaltypes.EthClient.EstimateGas(ctx, ethereum.CallMsg{
		From: fromAddress,
		To:   &contractAddress,
		Data: inputData,
	})
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to estimate gas: %v", err))
	}
	gasLimit := estimatedGas + (estimatedGas / 5)

	tx := types.NewTransaction(
		nonce,
		contractAddress,
		big.NewInt(0), // value = 0 for function call
		gasLimit,
		gasPrice,
		inputData,
	)

	return tx, nil
}
