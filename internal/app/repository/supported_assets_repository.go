package repository

import (
	"context"
	"database/sql"
	"fmt"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/model"
)

// SupportedAssetsRepository는 지원 자산 관련 데이터베이스 작업을 담당하는 구조체입니다.
type SupportedAssetsRepository struct {
	db *database.Connection
}

// NewSupportedAssetsRepository는 새로운 SupportedAssetsRepository를 생성합니다.
func NewSupportedAssetsRepository(db *database.Connection) *SupportedAssetsRepository {
	return &SupportedAssetsRepository{
		db: db,
	}
}

// GetSupportedAsset는 network와 currency로 지원 자산을 조회합니다.
func (r *SupportedAssetsRepository) GetSupportedAsset(ctx context.Context, network string, currency string) (*model.SupportedAsset, error) {
	query := `
		SELECT id, network, currency, token_address, decimals, is_enabled
		FROM supported_assets
		WHERE network = ? AND currency = ?
		LIMIT 1
	`

	var asset model.SupportedAsset
	err := r.db.QueryRowContext(ctx, query, network, currency).Scan(
		&asset.ID,
		&asset.Network,
		&asset.Currency,
		&asset.TokenAddress,
		&asset.Decimals,
		&asset.IsEnabled,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("asset not found: %s/%s", network, currency)
		}
		return nil, fmt.Errorf("query failed: %v", err)
	}

	return &asset, nil
}

// CheckSupportedAsset는 해당 currency가 지원되는지 확인합니다.
// _hint 패턴: currency만으로 지원 여부 확인
func (r *SupportedAssetsRepository) CheckSupportedAsset(ctx context.Context, currency string) (bool, error) {
	query := `
		SELECT COUNT(*)
		FROM supported_assets
		WHERE currency = ? AND is_enabled = true
		LIMIT 1
	`

	var count int
	err := r.db.QueryRowContext(ctx, query, currency).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("query failed: %v", err)
	}

	return count > 0, nil
}

// GetNetworkByCurrency는 currency에 해당하는 network를 반환합니다.
// 참고: 이 함수는 하나의 currency가 여러 network에 존재할 수 있으므로
// 실제로는 명시적으로 network를 지정해야 합니다.
func (r *SupportedAssetsRepository) GetNetworkByCurrency(ctx context.Context, currency string) (string, error) {
	// USDT, USDC 등은 여러 네트워크에 존재할 수 있으므로
	// 첫 번째로 발견된 enabled asset의 network를 반환
	query := `
		SELECT network
		FROM supported_assets
		WHERE currency = ? AND is_enabled = true
		LIMIT 1
	`

	var network string
	err := r.db.QueryRowContext(ctx, query, currency).Scan(&network)
	if err != nil {
		if err == sql.ErrNoRows {
			// 기본값
			return "mainnet", nil
		}
		return "", fmt.Errorf("query failed: %v", err)
	}

	return network, nil
}

// GetSupportedAssets는 모든 지원 자산 목록을 반환합니다.
func (r *SupportedAssetsRepository) GetSupportedAssets(ctx context.Context) ([]*model.SupportedAsset, error) {
	query := `SELECT id, network, currency, token_address, decimals, is_enabled FROM supported_assets`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("db query failed: %v", err)
	}
	defer rows.Close()

	var assets []*model.SupportedAsset
	for rows.Next() {
		var a model.SupportedAsset
		if err := rows.Scan(&a.ID, &a.Network, &a.Currency, &a.TokenAddress, &a.Decimals, &a.IsEnabled); err != nil {
			return nil, fmt.Errorf("row scan failed: %v", err)
		}
		assets = append(assets, &a)
	}
	return assets, nil
}
