package repository

import (
	"context"
	"database/sql"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
)

// CompanyMsigInfo는 회사 멀티시그 정보를 나타내는 구조체입니다.
type CompanyMsigInfo struct {
	ID                  int64  `json:"id" db:"id"`
	Network             string `json:"network" db:"network"`
	ChainID             int64  `json:"chain_id" db:"chain_id"`
	HotMsigAddress      string `json:"hot_msig_address" db:"hot_msig_address"`
	ColdMsigAddress     string `json:"cold_msig_address" db:"cold_msig_address"`
	ProposeAdminAddress string `json:"propose_admin_address" db:"propose_admin_address"`
	ApproveAdminAddress string `json:"approve_admin_address" db:"approve_admin_address"`
}

// CompanyMsigRepository는 회사 멀티시그 정보 데이터베이스 작업을 담당하는 구조체입니다.
type CompanyMsigRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewCompanyMsigRepository는 새로운 CompanyMsigRepository를 생성합니다.
func NewCompanyMsigRepository(db *database.Connection, logger logger.Logger) (*CompanyMsigRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &CompanyMsigRepository{
		db:     db,
		logger: logger,
	}, nil
}

// GetByNetwork는 네트워크로 회사 멀티시그 정보를 조회합니다.
func (r *CompanyMsigRepository) GetByNetwork(ctx context.Context, network string) (*CompanyMsigInfo, error) {
	query := `
		SELECT id, network, chain_id, hot_msig_address, cold_msig_address,
		       propose_admin_address, approve_admin_address
		FROM company_msig_info
		WHERE network = ?
		LIMIT 1
	`

	var info CompanyMsigInfo
	err := r.db.QueryRowContext(ctx, query, network).Scan(
		&info.ID,
		&info.Network,
		&info.ChainID,
		&info.HotMsigAddress,
		&info.ColdMsigAddress,
		&info.ProposeAdminAddress,
		&info.ApproveAdminAddress,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("회사 멀티시그 정보 조회 실패", err, map[string]interface{}{
			"network": network,
		})
		return nil, fmt.Errorf("회사 멀티시그 정보 조회 실패: %w", err)
	}

	return &info, nil
}
