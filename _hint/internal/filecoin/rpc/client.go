package rpc

import (
	"context"

	filecoin_view "fm-go-rpc/internal/chains/filecoin/view"
	lotustypes "fm-go-rpc/types/lotus"
)

// Client provides Filecoin RPC helpers required by the domain layer.
type Client interface {
	WaitMessage(ctx context.Context, cid string) (*lotustypes.MessageReceipt, error)
	DecodeReturn(raw []byte) ([]byte, error)
	SearchMessage(ctx context.Context, cid string) (*lotustypes.SearchMsgResult, error)
	HeadHeight(ctx context.Context) (uint64, error)
}

type client struct{}

func NewClient() Client {
	return &client{}
}

func (c *client) WaitMessage(ctx context.Context, cid string) (*lotustypes.MessageReceipt, error) {
	receipt, err := filecoin_view.CheckMessageStatus(ctx, cid)
	if err != nil {
		return nil, err
	}
	return &receipt, nil
}

func (c *client) DecodeReturn(raw []byte) ([]byte, error) {
	if raw == nil {
		return nil, nil
	}
	return filecoin_view.LotusDecodingCbor(raw)
}

func (c *client) SearchMessage(ctx context.Context, cid string) (*lotustypes.SearchMsgResult, error) {
	// CheckStateSearchMsg does not accept a context, so ctx is currently unused.
	return filecoin_view.CheckStateSearchMsg(cid)
}

func (c *client) HeadHeight(ctx context.Context) (uint64, error) {
	return filecoin_view.GetFilecoinHeadHeight()
}
