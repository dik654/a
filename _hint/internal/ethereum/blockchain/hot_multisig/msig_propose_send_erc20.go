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

func MsigProposeSendErc20(ctx context.Context, tokenAddress, hotMsigAddress, toAddress, tokenAmountStr string) (*types.Transaction, error) {
	contractAddress := common.HexToAddress(hotMsigAddress)
	fromAddress := common.HexToAddress(internaltypes.SUB_AWS_ETH_ADDRESS)
	parsedABI, err := abi.JSON(strings.NewReader(string(jsonabi.TokenMultisigABI)))
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to parse abi: %v", err))
	}

	value, ok := new(big.Int).SetString(tokenAmountStr, 10)
	if !ok {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: invalid amount string: %s", tokenAmountStr))
	}

	inputData, err := parsedABI.Pack("submitERC20Transaction", common.HexToAddress(tokenAddress), common.HexToAddress(toAddress), value)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to abi packing: %v", err))
	}

	nonce, err := geth_internaltypes.EthClient.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to get nonce: %v", err))
	}

	gasPrice, err := geth_internaltypes.EthClient.SuggestGasPrice(ctx)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to suggest gas price: %v", err))
	}

	estimatedGas, err := geth_internaltypes.EthClient.EstimateGas(ctx, ethereum.CallMsg{
		From:  fromAddress,
		To:    &contractAddress, // Correct way: take address of a variable
		Data:  inputData,
		Value: big.NewInt(0), // Specify value if not sending ETH (for function calls)
	})
	if err != nil {
		// Log the error more verbosely, as gas estimation can fail for various reasons
		// (e.g., contract revert, insufficient balance for simulation).
		fmt.Printf("Error estimating gas: %v\n", err) // Temporary debug print
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to estimate gas: %v", err))
	}

	// Add a buffer to the estimated gas limit for safety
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
