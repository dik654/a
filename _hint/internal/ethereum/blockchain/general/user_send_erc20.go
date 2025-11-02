package blockchain

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"fm-go-rpc/internal/errs"
	"fm-go-rpc/pkg/jsonabi"
	internaltypes "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func UserSendERC20(ctx context.Context, fromAddressStr, tokenContractAddressStr, toAddressStr, amountStr string) (*types.Transaction, error) {
	fromAddress := common.HexToAddress(fromAddressStr)
	tokenContractAddress := common.HexToAddress(tokenContractAddressStr)
	toAddress := common.HexToAddress(toAddressStr)

	// 1. amount 파싱
	amount := new(big.Int)
	if _, ok := amount.SetString(amountStr, 10); !ok {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("invalid amount string: %s", amountStr))
	}

	// 2. ABI 파싱
	parsedABI, err := abi.JSON(strings.NewReader(string(jsonabi.Erc20ABI)))
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to parse ERC20 ABI: %v", err))
	}

	// 3. transfer 함수 인코딩
	data, err := parsedABI.Pack("transfer", toAddress, amount)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to pack ERC20 transfer: %v", err))
	}

	// 4. nonce, gas, gasPrice
	nonce, err := internaltypes.EthClient.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to get nonce: %v", err))
	}
	fmt.Printf("DEBUG: from=%s, nonce=%d\n", fromAddress.Hex(), nonce)

	gasPrice, err := internaltypes.EthClient.SuggestGasPrice(ctx)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to suggest gas price: %v", err))
	}

	msg := ethereum.CallMsg{
		From: fromAddress,
		To:   &tokenContractAddress,
		Data: data,
	}
	estimatedGas, err := internaltypes.EthClient.EstimateGas(ctx, msg)
	if err != nil {
		estimatedGas = 100000 // fallback
	}

	// 5. 트랜잭션 생성 (value = 0, to = token contract, data = transfer)
	tx := types.NewTransaction(
		nonce,
		tokenContractAddress,
		big.NewInt(0),
		estimatedGas+(estimatedGas/10),
		gasPrice,
		data,
	)

	return tx, nil
}
