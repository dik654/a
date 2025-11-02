package application

// import (
// 	"fm-go-rpc/internal/web_facade/models"
// 	repository "fm-go-rpc/internal/web_facade/repository/user_borrow_info"

// 	"github.com/shopspring/decimal"
// )

// func GetUserBorrowInfo(userUuid, network, currency string) (*models.UserBorrowInfo, error) {
// 	info, err := repository.GetUserBorrowInfo(userUuid, network, currency)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if info == nil {
// 		// Lazy Init
// 		info = &models.UserBorrowInfo{
// 			UserUUID:               userUuid,
// 			Network:                network,
// 			Currency:               currency,
// 			CreditLevel:            "0",
// 			UserTotalBorrow:        decimal.Zero,
// 			UserLockedPrincipal:    decimal.Zero,
// 			UserRepayablePrincipal: decimal.Zero,
// 			UserRepaidPrincipal:    decimal.Zero,
// 			UserRepaidFee:          decimal.Zero,
// 			UserRepayableFee:       decimal.Zero,
// 		}

// 		err := repository.UpsertUserBorrowInfo(info)
// 		if err != nil {
// 			return nil, err
// 		}
// 	}

// 	return info, nil
// }
