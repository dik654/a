package blockchain

import (
	"context"
	"encoding/hex"
	types "fm-go-rpc/types/geth"
	"fmt"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

// revert reason 추출
func GetRevertReason(ctx context.Context, txHash common.Hash) (string, error) {
	tx, isPending, err := types.EthClient.TransactionByHash(ctx, txHash)
	if err != nil {
		return "", fmt.Errorf("failed to get tx: %v", err)
	}
	if isPending {
		return "", fmt.Errorf("transaction is pending")
	}

	chainID, err := types.EthClient.NetworkID(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get chainID: %v", err)
	}

	signer := ethtypes.NewEIP155Signer(chainID)
	from, err := ethtypes.Sender(signer, tx)
	if err != nil {
		return "", fmt.Errorf("failed to get sender address: %v", err)
	}

	callMsg := ethereum.CallMsg{
		From:     from,
		To:       tx.To(),
		Gas:      tx.Gas(),
		GasPrice: tx.GasPrice(),
		Value:    tx.Value(),
		Data:     tx.Data(),
	}

	// 상태 변경 없이 실행 (ctx 기반)
	output, err := types.EthClient.CallContract(ctx, callMsg, nil)
	if err != nil {
		return "", fmt.Errorf("CallContract failed: %v", err)
	}

	if len(output) < 4 || hex.EncodeToString(output[:4]) != "08c379a0" {
		return "", fmt.Errorf("not a standard revert message")
	}

	reason, err := abi.UnpackRevert(output)
	if err != nil {
		return "", fmt.Errorf("failed to unpack revert reason: %v", err)
	}

	return reason, nil
}
