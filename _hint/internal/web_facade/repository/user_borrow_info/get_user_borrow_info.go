package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/errs"
// 	"fm-go-rpc/internal/web_facade/models"
// 	"fm-go-rpc/types"
// 	"fmt"
// )

// func GetUserBorrowInfo(userUUID, network, currency string) (*models.UserBorrowInfo, error) {
// 	query := `
// SELECT
// 	user_uuid, network, currency, credit_level,
// 	user_total_borrow, user_locked_principal,
// 	user_repayable_principal, user_repaid_principal,
// 	user_repaid_fee, user_repayable_fee
// FROM user_borrow_info
// WHERE user_uuid = ? AND network = ? AND currency = ?
// LIMIT 1;
// `
// 	var info models.UserBorrowInfo
// 	err := types.DB.QueryRow(query, userUUID, network, currency).Scan(
// 		&info.UserUUID,
// 		&info.Network,
// 		&info.Currency,
// 		&info.CreditLevel,
// 		&info.UserTotalBorrow,
// 		&info.UserLockedPrincipal,
// 		&info.UserRepayablePrincipal,
// 		&info.UserRepaidPrincipal,
// 		&info.UserRepaidFee,
// 		&info.UserRepayableFee,
// 	)
// 	if err != nil {
// 		if err == sql.ErrNoRows {
// 			return nil, nil
// 		}
// 		return nil, errs.Wrap(errs.ErrDBQuery, fmt.Errorf("GetUserBorrowInfo failed: %v", err))
// 	}
// 	return &info, nil
// }
