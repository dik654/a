package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/web_facade/models"
// 	"fmt"
// )

// func GetTotalBorrowInfo(tx *sql.Tx, network, currency string) (*models.TotalBorrowInfo, error) {
// 	query := `
// 	SELECT network, currency,
// 		total_borrowed,
// 		total_locked_principal,
// 		total_repayable_principal,
// 		total_repay_fees,
// 		total_repayable_fees,
// 		total_repaid_fees,
// 		created_at
// 	FROM total_borrow_info
// 	WHERE network = ? AND currency = ?
// 	`

// 	row := tx.QueryRow(query, network, currency)

// 	var info models.TotalBorrowInfo
// 	err := row.Scan(
// 		&info.Network,
// 		&info.Currency,
// 		&info.TotalBorrowed,
// 		&info.TotalLockedPrincipal,
// 		&info.TotalRepayablePrincipal,
// 		&info.TotalRepayFees,
// 		&info.TotalRepayableFees,
// 		&info.TotalRepaidFees,
// 		&info.CreatedAt,
// 	)
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return nil, nil
// 		}
// 		return nil, fmt.Errorf("get total_borrow_info failed: %w", err)
// 	}
// 	return &info, nil
// }
