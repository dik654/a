package handler

import (
	"context"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/internal/app/service/codevasp"
	"new-fm-go-rpc/proto/web_facade"
)

// WebFacadeHandler는 WebFacadeService의 gRPC 핸들러입니다.
type WebFacadeHandler struct {
	web_facade.UnimplementedWebFacadeServiceServer
	logger                 logger.Logger
	taskRepository         repository.TaskRepository
	transactionRepository  repository.TransactionRecordRepository
	depositRepository      repository.DepositTransactionRecordRepository
	withdrawRepository     repository.WithdrawTransactionRecordRepository
	walletRepository       *repository.UserWalletAddressRepository
	userKmsKeyIDRepository *repository.UserKMSKeyIDRepository
	userWalletService      UserWalletService
	companyFeeRepository   *repository.CompanyFeeRepository
	companyMsigRepository  *repository.CompanyMsigRepository
	msigQueueRepository    *repository.MsigTransactionQueueRepository
	codeVaspService        CodeVaspServiceInterface
	db                     *database.Connection
}

// CodeVaspServiceInterface는 CodeVASP API 호출을 처리하는 서비스 인터페이스입니다.
type CodeVaspServiceInterface interface {
	RequestVerifyAddress(ctx context.Context, currency, address, remotePublicKey string) (*codevasp.VerifyAddressResponse, error)
	RequestPreliminaryTransfer(ctx context.Context, transferID, network, currency, withdrawAddress, amount, tokenPriceAtTime string, remotePublicKey string, ivmsPayload map[string]interface{}) (*codevasp.PreliminaryTransferResponse, error)
	FinishTransfer(ctx context.Context, transferID, status, reasonType string, remotePublicKey string) (*codevasp.FinishTransferResponse, error)
	ReportTransferResult(ctx context.Context, transferID, txid, vout string, remotePublicKey string) (*codevasp.ReportTransferResultResponse, error)
	LookupVasp(ctx context.Context, currency, address, network string) (*codevasp.VaspLookupResponse, error)
}

// UserWalletService는 사용자 지갑 서비스 인터페이스입니다.
type UserWalletService interface {
	CreateKey(ctx context.Context, userUUID string) (string, error)
	GetKeyIDByAlias(ctx context.Context, userUUID string) (string, error)
	GetEthereumAddress(ctx context.Context, keyID string) (string, error)
	GetFilecoinAddress(ctx context.Context, keyID string) (string, error)
}

// NewWebFacadeHandler는 새로운 WebFacadeHandler를 생성합니다.
func NewWebFacadeHandler(
	logger logger.Logger,
	taskRepository repository.TaskRepository,
	transactionRepository repository.TransactionRecordRepository,
	depositRepository repository.DepositTransactionRecordRepository,
	withdrawRepository repository.WithdrawTransactionRecordRepository,
	walletRepository *repository.UserWalletAddressRepository,
	userKmsKeyIDRepository *repository.UserKMSKeyIDRepository,
	userWalletService UserWalletService,
	companyFeeRepository *repository.CompanyFeeRepository,
	companyMsigRepository *repository.CompanyMsigRepository,
	msigQueueRepository *repository.MsigTransactionQueueRepository,
	codeVaspService CodeVaspServiceInterface,
	db *database.Connection,
) *WebFacadeHandler {
	return &WebFacadeHandler{
		logger:                 logger,
		taskRepository:         taskRepository,
		transactionRepository:  transactionRepository,
		depositRepository:      depositRepository,
		withdrawRepository:     withdrawRepository,
		walletRepository:       walletRepository,
		userKmsKeyIDRepository: userKmsKeyIDRepository,
		userWalletService:      userWalletService,
		companyFeeRepository:   companyFeeRepository,
		companyMsigRepository:  companyMsigRepository,
		msigQueueRepository:    msigQueueRepository,
		codeVaspService:        codeVaspService,
		db:                     db,
	}
}
