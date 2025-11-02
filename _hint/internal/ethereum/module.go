package ethereum

import (
	appcontext "fm-go-rpc/internal/appcontext"
	"fm-go-rpc/internal/chains/ethereum/domain"
	"fm-go-rpc/internal/chains/ethereum/repository"
	ethrpc "fm-go-rpc/internal/chains/ethereum/rpc"
)

// Components bundles the Ethereum-specific dependencies that are injected into the plugin module.
type Components struct {
	Domain *domain.Service
	RPC    ethrpc.Client
}

func NewComponents(appCtx *appcontext.AppContext) *Components {
	repo := repository.New(appCtx.DB)
	domainSvc := domain.NewService(repo, domain.NewHandlerRegistry())
	return &Components{
		Domain: domainSvc,
		RPC:    ethrpc.NewClient(),
	}
}
