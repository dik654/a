package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/web_facade/models"
// 	"fmt"
// )

// func InsertTotalBorrowInfo(tx *sql.Tx, info *models.TotalBorrowInfo) error {
// 	query := `
// 	INSERT INTO total_borrow_info (
// 		network, currency,
// 		total_borrowed,
// 		total_locked_principal,
// 		total_repayable_principal,
// 		total_repay_fees,
// 		total_repayable_fees,
// 		total_repaid_fees
// 	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
// 	`

// 	_, err := tx.Exec(query,
// 		info.Network,
// 		info.Currency,
// 		info.TotalBorrowed.String(),
// 		info.TotalLockedPrincipal.String(),
// 		info.TotalRepayablePrincipal.String(),
// 		info.TotalRepayFees.String(),
// 		info.TotalRepayableFees.String(),
// 		info.TotalRepaidFees.String(),
// 	)
// 	if err != nil {
// 		return fmt.Errorf("insert total_borrow_info failed: %w", err)
// 	}
// 	return nil
// }
