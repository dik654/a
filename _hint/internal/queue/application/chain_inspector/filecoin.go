package chain_inspector

import (
	"context"
	filecoin_view "fm-go-rpc/internal/chains/filecoin/view"
)

type FilecoinInspector struct{}

func NewFilecoinInspector() *FilecoinInspector { return &FilecoinInspector{} }

func (i *FilecoinInspector) GetIncludedHeight(ctx context.Context, _ string, txHash string) (uint64, bool, error) {
	r, err := filecoin_view.CheckStateSearchMsg(txHash)
	if err != nil || r == nil {
		return 0, false, nil
	}
	// height > 0 or tipset len > 0 면 포함된 것으로 취급
	if r.Height <= 0 && len(r.TipSet) == 0 {
		return 0, false, nil
	}
	return uint64(r.Height), true, nil
}

func (i *FilecoinInspector) GetHead(ctx context.Context, _ string) (uint64, error) {
	return filecoin_view.GetFilecoinHeadHeight()
}
