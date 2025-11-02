package repository

// import (
// 	"fm-go-rpc/internal/errs"
// 	"fm-go-rpc/internal/web_facade/models"
// 	"fm-go-rpc/types"
// 	"fmt"
// )

// func UpsertUserBorrowInfo(info *models.UserBorrowInfo) error {
// 	query := `
// INSERT INTO user_borrow_info (
// 	user_uuid, network, currency, credit_level,
// 	user_total_borrow, user_locked_principal,
// 	user_repayable_principal, user_repaid_principal,
// 	user_repaid_fee, user_repayable_fee
// ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
// ON DUPLICATE KEY UPDATE id = id;
// `

// 	_, err := types.DB.Exec(query,
// 		info.UserUUID,
// 		info.Network,
// 		info.Currency,
// 		info.CreditLevel,
// 		info.UserTotalBorrow,
// 		info.UserLockedPrincipal,
// 		info.UserRepayablePrincipal,
// 		info.UserRepaidPrincipal,
// 		info.UserRepaidFee,
// 		info.UserRepayableFee,
// 	)
// 	if err != nil {
// 		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("UpsertUserBorrowInfo failed: %v", err))
// 	}
// 	return nil
// }
