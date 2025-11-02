package handler

import (
	"fm-go-rpc/internal/database"
	"fm-go-rpc/internal/logger"
	"fm-go-rpc/internal/utility"
	"fm-go-rpc/internal/web_facade/repository"
	"fm-go-rpc/pkg/web_facade"
)

type WebFacadeServer struct {
	web_facade.WebFacadeServiceServer
	dbService  database.DatabaseService
	logger     logger.LoggerService
	utility    utility.UtilityService
	repository *repository.Repository
}

// NewWebFacadeServer creates a new WebFacadeServer with injected dependencies
func NewWebFacadeServer(
	dbService database.DatabaseService,
	logger logger.LoggerService,
	utility utility.UtilityService,
) *WebFacadeServer {
	return &WebFacadeServer{
		dbService:  dbService,
		logger:     logger,
		utility:    utility,
		repository: repository.NewRepository(dbService, logger),
	}
}
