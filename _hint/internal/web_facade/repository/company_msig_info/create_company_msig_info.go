package repository

// 쿼리로 admin 페이지에서 조작할 경우 위험하다고 직접 DB에 삽입하는 방식으로 처리하자고 요청 받음
// func CreateCompanyMsigInfo(network, currency string) error {
// 	query := `
// 		INSERT INTO company_msig_info (network, chain_id, hot_msig_address, cold_msig_address, propose_admin_address, approve_admin_address)
// 		VALUES (?, ?, ?, ?, ?, ?)
// 	`

// 	_, err := types.DB.Exec(query, info.Network, info.ChainId, info.HotMsigAddress, info.ColdMsigAddress, info.ProposeAdminAddress, info.ApproveAdminAddress)
// 	if err != nil {
// 		return fmt.Errorf("create company_msig_info failed: %w", err)
// 	}
// 	return nil
// }
