package handler

import (
	"context"
	"database/sql"

	"new-fm-go-rpc/internal/app/infrastructure/codevasp"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
	"new-fm-go-rpc/internal/app/service/blockchain/interfaces"
	"new-fm-go-rpc/internal/app/service/java_backend"
	"new-fm-go-rpc/internal/app/service/vasp"
	"new-fm-go-rpc/proto/code_vasp"
)

// CodeVaspHandler는 CodeVaspService의 gRPC 핸들러입니다.
//
// 구조: 이 핸들러는 CodeVASP 프로토콜 구현을 담당하며,
// 실제 비즈니스 로직은 다음 파일들로 분리되어 있습니다:
//   - code_vasp_verify.go: 주소 및 트랜잭션 ID 검증
//   - code_vasp_transfer.go: 사전 이전 및 온체인 이전 처리
//   - code_vasp_status.go: 이전 상태 조회 및 업데이트, 송신자 데이터 조회
//   - code_vasp_helpers.go: 공통 헬퍼 함수들
type CodeVaspHandler struct {
	code_vasp.UnimplementedCodeVaspServiceServer
	logger                logger.Logger
	db                    *sql.DB
	codeVaspClient        *codevasp.CodeVASPClient
	codeVaspRepo          *repository.CodeVaspRepository
	userWalletAddressRepo *repository.UserWalletAddressRepository
	supportedAssetsRepo   *repository.SupportedAssetsRepository
	companyFeeRepo        *repository.CompanyFeeRepository
	transactionViews      map[string]interfaces.TransactionView // network → TransactionView
	javaBackendClient     *java_backend.JavaBackendClient       // Java 백엔드 API 클라이언트
	vaspRegistry          *vasp.RegistryService                 // VASP 레지스트리 서비스
}

// NewCodeVaspHandler는 새로운 CodeVaspHandler를 생성합니다.
func NewCodeVaspHandler(
	logger logger.Logger,
	db *sql.DB,
	codeVaspClient *codevasp.CodeVASPClient,
	codeVaspRepo *repository.CodeVaspRepository,
	userWalletAddressRepo *repository.UserWalletAddressRepository,
	supportedAssetsRepo *repository.SupportedAssetsRepository,
	companyFeeRepo *repository.CompanyFeeRepository,
	transactionViews map[string]interfaces.TransactionView,
	javaBackendClient *java_backend.JavaBackendClient,
	vaspRegistry *vasp.RegistryService,
) *CodeVaspHandler {
	return &CodeVaspHandler{
		logger:                logger,
		db:                    db,
		codeVaspClient:        codeVaspClient,
		codeVaspRepo:          codeVaspRepo,
		userWalletAddressRepo: userWalletAddressRepo,
		supportedAssetsRepo:   supportedAssetsRepo,
		companyFeeRepo:        companyFeeRepo,
		transactionViews:      transactionViews,
		javaBackendClient:     javaBackendClient,
		vaspRegistry:          vaspRegistry,
	}
}

// CodeGetHealthCheck는 헬스체크를 처리합니다.
// GET /v1/health
func (h *CodeVaspHandler) CodeGetHealthCheck(
	ctx context.Context,
	req *code_vasp.CodeGetHealthCheckRequest,
) (*code_vasp.CodeGetHealthCheckResponse, error) {
	// 헬스체크 - 빈 응답 반환
	return &code_vasp.CodeGetHealthCheckResponse{}, nil
}
