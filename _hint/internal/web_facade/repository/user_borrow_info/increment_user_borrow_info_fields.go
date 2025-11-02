package repository

// import (
// 	"database/sql"
// 	"fm-go-rpc/internal/errs"
// 	"fmt"
// )

// // 사용 예시:
// // err := repository.IncrementUserBorrowFields(
// // 	db,
// // 	"user-abc",
// // 	"filecoin",
// // 	"FIL",
// // 	map[string]string{
// // 		"user_total_borrow":       "5.0",
// // 		"user_repayable_principal": "2.5",
// // 		"user_repaid_fee":          "0.1",
// // 	},
// // )

// func IncrementUserBorrowFields(
// 	tx *sql.Tx,
// 	userUUID, network, currency string,
// 	deltas map[string]string,
// ) error {
// 	validFields := map[string]bool{
// 		"user_total_borrow":        true,
// 		"user_locked_principal":    true,
// 		"user_repayable_principal": true,
// 		"user_repaid_principal":    true,
// 		"user_repaid_fee":          true,
// 		"user_repayable_fee":       true,
// 	}

// 	setClause := ""
// 	args := []interface{}{}

// 	for field, delta := range deltas {
// 		if !validFields[field] {
// 			return errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("invalid field name: %s", field))
// 		}
// 		if setClause != "" {
// 			setClause += ", "
// 		}
// 		setClause += fmt.Sprintf("%s = %s + ?", field, field)
// 		args = append(args, delta)
// 	}

// 	if setClause == "" {
// 		return errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("user_borrow_info: no valid fields to update"))
// 	}

// 	query := fmt.Sprintf(`
// UPDATE user_borrow_info
// SET %s
// WHERE user_uuid = ? AND network = ? AND currency = ?`, setClause)
// 	args = append(args, userUUID, network, currency)

// 	res, err := tx.Exec(query, args...)
// 	if err != nil {
// 		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("increment user_borrow_info failed: %v", err))
// 	}
// 	rows, err := res.RowsAffected()
// 	if err != nil {
// 		return errs.Wrap(errs.ErrDBQuery, fmt.Errorf("get rows affected failed: %v", err))
// 	}
// 	if rows == 0 {
// 		return errs.Wrap(errs.ErrDBNotFound, fmt.Errorf("no user_borrow_info row found for uuid=%s, network=%s, currency=%s", userUUID, network, currency))
// 	}
// 	return nil
// }
