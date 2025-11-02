package view

import (
	"context"
	"fmt"

	"fm-go-rpc/internal/errs"
	types "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

func WaitForTransactionAndGetReceipt(ctx context.Context, tx *ethtypes.Transaction) (*ethtypes.Receipt, error) {
	// bind.WaitMined는 Go-Ethereum의 accounts/abi/bind 패키지에 포함된 편리한 함수입니다.
	// 이를 사용하려면 해당 패키지를 임포트하고, client와 txHash를 넘겨주면 됩니다.
	// 별도의 의존성을 추가하고 싶지 않다면 아래 수동 폴링 방식을 사용할 수 있습니다.
	receipt, err := bind.WaitMined(ctx, types.EthClient, tx)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to wait for transaction to be mined %v", err))
	}

	// 또는 수동 폴링 방식 (bind.WaitMined 사용하지 않을 경우)
	/*
		var receipt *ethtypes.Receipt
		for {
			select {
			case <-ctx.Done():
				return nil, ctx.Err() // Context canceled or timed out
			default:
				receipt, err = client.TransactionReceipt(ctx, txHash)
				if err == ethereum.NotFound {
					time.Sleep(time.Second) // 1초 대기 후 다시 시도
					continue
				} else if err != nil {
					return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("failed to get transaction receipt %v", err))
				}
				if receipt != nil {
					break // Receipt found, exit loop
				}
			}
		}
	*/

	fmt.Printf("Transaction %s mined successfully in block %d\n", tx.Hash().Hex(), receipt.BlockNumber)
	return receipt, nil
}
