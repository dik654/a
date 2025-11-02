package view

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// big.Int 타입을 위해 임포트

// types 패키지 임포트

func GetTransactionByHash(ctx context.Context, client *ethclient.Client, txHash string) error {
	hash := common.HexToHash(txHash)

	tx, isPending, err := client.TransactionByHash(ctx, hash)
	if err != nil {
		return fmt.Errorf("failed to fetch tx: %w", err)
	}

	// -------------------------------------------------------------
	// 에러가 발생한 부분 (tx.AsMessage)을 다음 코드로 대체합니다.
	// -------------------------------------------------------------

	// 트랜잭션의 Sender(From) 주소를 얻기 위해 ChainID가 필요합니다.
	// 일반적으로 현재 연결된 네트워크의 ChainID를 가져옵니다.
	// 트랜잭션이 Pending 상태가 아닐 경우에만 sender를 복구할 수 있습니다.
	var from common.Address
	if !isPending {
		// 현재 연결된 클라이언트의 ChainID를 가져옵니다.
		chainID, err := client.ChainID(ctx)
		if err != nil {
			return fmt.Errorf("failed to get chain ID: %w", err)
		}

		// types.Sender 함수를 사용하여 From 주소를 복구합니다.
		fromAddr, err := types.Sender(types.NewEIP155Signer(chainID), tx)
		if err != nil {
			// EIP-155 서명이 아닌 레거시 트랜잭션일 경우 다른 Signer를 시도할 수 있습니다.
			// 여기서는 가장 흔한 EIP-155 Signer를 사용합니다.
			// 추가적으로 types.HomesteadSigner, types.FrontierSigner 등을 시도해볼 수 있습니다.
			return fmt.Errorf("failed to recover sender from tx: %w", err)
		}
		from = fromAddr
	} else {
		// Pending 트랜잭션의 경우 From 주소를 바로 알 수 없을 수 있습니다.
		// 이 경우 "Pending" 또는 "Unknown" 등으로 표시하거나,
		// 트랜잭션이 블록에 포함될 때까지 기다려야 합니다.
		// 여기서는 0x000...으로 임시 처리하거나, 다른 로직을 추가할 수 있습니다.
		from = common.Address{} // 0x000...
		fmt.Println("Warning: Sender address for pending transaction might be unavailable or incorrect.")
	}

	fmt.Println("Hash:          ", tx.Hash().Hex())
	fmt.Println("From:          ", from.Hex())          // 복구된 From 주소 사용
	fmt.Println("To:            ", tx.To())             // *common.Address (may be nil for contract creation)
	fmt.Println("Value:         ", tx.Value().String()) // *big.Int
	fmt.Println("Gas:           ", tx.Gas())
	fmt.Println("GasPrice:      ", tx.GasPrice()) // *big.Int
	fmt.Println("Nonce:         ", tx.Nonce())
	fmt.Println("Is Pending:    ", isPending)

	return nil
}
