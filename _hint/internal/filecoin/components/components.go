package components

import (
	appcontext "fm-go-rpc/internal/appcontext"
	"fm-go-rpc/internal/chains/filecoin/domain"
	"fm-go-rpc/internal/chains/filecoin/repository"
	filecoinrpc "fm-go-rpc/internal/chains/filecoin/rpc"
)

// Components aggregates the Filecoin-specific dependencies that are injected into the plugin module.
type Components struct {
	Domain *domain.Service
	RPC    filecoinrpc.Client
}

func New(appCtx *appcontext.AppContext) *Components {
	repo := repository.New(appCtx.DB)
	rpcClient := filecoinrpc.NewClient()
	domainSvc := domain.NewService(repo, rpcClient, domain.NewHandlerRegistry())

	return &Components{
		Domain: domainSvc,
		RPC:    rpcClient,
	}
}
