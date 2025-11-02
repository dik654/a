package repository

import (
	"context"
	"database/sql"
	"fm-go-rpc/internal/web_facade/models"
	"fm-go-rpc/types"
	"fmt"
)

func GetCompanyMsigInfoByNetwork(ctx context.Context, network string) (*models.CompanyMsigInfo, error) {
	query := `
		SELECT id, network, chain_id, hot_msig_address, cold_msig_address, propose_admin_address, approve_admin_address
		FROM company_msig_info
		WHERE network = ?
	`

	row := types.DB.QueryRowContext(ctx, query, network)

	var info models.CompanyMsigInfo
	err := row.Scan(&info.ID, &info.Network, &info.ChainId, &info.HotMsigAddress, &info.ColdMsigAddress, &info.ProposeAdminAddress, &info.ApproveAdminAddress)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get company_msig_info failed: %w", err)
	}

	return &info, nil
}
