package chain_inspector

import (
	"context"
	"fmt"

	ethereum_view "fm-go-rpc/internal/chains/ethereum/view"
	filecoin_view "fm-go-rpc/internal/chains/filecoin/view"

	gethtypes "fm-go-rpc/types/geth"

	"github.com/ethereum/go-ethereum/common"
)

type DefaultInspector struct{}

func NewDefaultInspector() *DefaultInspector { return &DefaultInspector{} }

func (d *DefaultInspector) GetIncludedHeight(ctx context.Context, net, txHash string) (uint64, bool, error) {
	switch net {
	case "ETH":
		receipt, err := ethereum_view.CheckMessageStatus(ctx, common.HexToHash(txHash))
		if err != nil || receipt == nil {
			return 0, false, err
		}
		if receipt.BlockNumber == nil {
			// 아직 미포함(pending)
			return 0, false, nil
		}
		// 실패 트랜잭션도 “포함”은 되었을 수 있으니, 여기서 실패 처리 정책은 워커에서 하거나 여기서 bool로 내려도 됨
		return receipt.BlockNumber.Uint64(), true, nil

	case "FIL":
		r, err := filecoin_view.CheckStateSearchMsg(txHash)
		if err != nil || r == nil {
			return 0, false, err
		}
		if !(r.Height > 0 || len(r.TipSet) > 0) {
			return 0, false, nil
		}
		return uint64(r.Height), true, nil

	default:
		return 0, false, fmt.Errorf("unknown network: %s", net)
	}
}

func (d *DefaultInspector) GetHead(ctx context.Context, net string) (uint64, error) {
	switch net {
	case "ETH":
		hdr, err := gethtypes.EthClient.HeaderByNumber(ctx, nil)
		if err != nil {
			return 0, err
		}
		return hdr.Number.Uint64(), nil
	case "FIL":
		return filecoin_view.GetFilecoinHeadHeight()
	default:
		return 0, fmt.Errorf("unknown network: %s", net)
	}
}
