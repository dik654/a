package chain_inspector

import (
	"context"
	gethtypes "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum/common"
)

type EthereumInspector struct{}

func NewEthereumInspector() *EthereumInspector { return &EthereumInspector{} }

func (i *EthereumInspector) GetIncludedHeight(ctx context.Context, _ string, txHash string) (uint64, bool, error) {
	receipt, err := gethtypes.EthClient.TransactionReceipt(ctx, common.HexToHash(txHash))
	if err != nil || receipt == nil || receipt.BlockNumber == nil {
		// 아직 미포함일 수 있음 → ok=false
		return 0, false, nil
	}
	return receipt.BlockNumber.Uint64(), true, nil
}

func (i *EthereumInspector) GetHead(ctx context.Context, _ string) (uint64, error) {
	h, err := gethtypes.EthClient.HeaderByNumber(ctx, nil)
	if err != nil {
		return 0, err
	}
	return h.Number.Uint64(), nil
}
