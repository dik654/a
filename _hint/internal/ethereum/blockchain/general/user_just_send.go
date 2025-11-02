package blockchain

import (
	"context"
	"fmt"
	"math/big"

	"fm-go-rpc/internal/errs"
	geth_internaltypes "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func UserJustSend(ctx context.Context, fromAddressStr, toAddressStr, amountStr string) (*types.Transaction, error) {
	fromAddress := common.HexToAddress(fromAddressStr)

	nonce, err := geth_internaltypes.EthClient.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to get nonce for %s: %v", fromAddressStr, err))
	}

	to := common.HexToAddress(toAddressStr)

	// 10진수로 파싱
	value, ok := new(big.Int).SetString(amountStr, 10)
	if !ok {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: invalid amount string: %s", amountStr))
	}

	gasPrice, err := geth_internaltypes.EthClient.SuggestGasPrice(ctx)
	if err != nil {
		return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to suggest gas price: %v", err))
	}

	var gasLimit uint64
	estimatedGas, err := geth_internaltypes.EthClient.EstimateGas(ctx, ethereum.CallMsg{
		From:  fromAddress,
		To:    &to, // `To`는 *common.Address 포인터 타입입니다.
		Value: value,
		Data:  nil, // ETH 전송이므로 데이터 없음
	})
	if err != nil {
		fmt.Printf("Error estimating gas for simple ETH transfer: %v\n", err) // 디버깅 출력
		// 일반적인 ETH 전송 실패는 거의 없으므로, 기본값으로 대체하거나 오류 처리
		// return nil, errs.Wrap(errs.ErrInternal, fmt.Errorf("ethereum blockchain: failed to estimate gas: %v", err))
		gasLimit = uint64(21000) // 추정 실패 시 기본값으로 폴백
	} else {
		gasLimit = estimatedGas + (estimatedGas / 10) // 10% 여유분 추가
	}

	tx := types.NewTransaction(nonce, to, value, gasLimit, gasPrice, nil)

	return tx, nil
}
