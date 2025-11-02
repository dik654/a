package handler

// import (
// 	"context"
// 	"fm-go-rpc/internal/errs"
// 	"fm-go-rpc/internal/web_facade/models"
// 	company_fee_info_repository "fm-go-rpc/internal/web_facade/repository/company_fee_info"
// 	company_msig_info_repository "fm-go-rpc/internal/web_facade/repository/company_msig_info"
// 	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
// 	repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
// 	cvpb "fm-go-rpc/pkg/web_facade"
// 	"fm-go-rpc/types"
// 	"fm-go-rpc/utils"
// 	"fmt"
// 	"time"

// 	"github.com/shopspring/decimal"
// )

// func (s *WebFacadeServer) PostUserBorrowRequest(ctx context.Context, req *cvpb.PostUserBorrowRequestRequest) (*cvpb.PostUserBorrowRequestResponse, error) {
// 	// 유저 대출 요청
// 	// request로 받은 network, currency, 거래소, 지갑주소, 한글 이름, 영문 이름, 현재 가격
// 	now := time.Now()
// 	txUuid := utils.GenerateUUIDv4()
// 	requestedAmount, err := decimal.NewFromString(req.Amount)
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to amount string to decimal")))
// 	}
// 	supportedAssetInfo, err := supported_asset_repository.GetSupportedAsset(req.Network, req.Currency)
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to get supported asset info")))
// 	}
// 	requestedAmount = requestedAmount.Shift(-supportedAssetInfo.Decimals)

// 	reserveAmount := requestedAmount.Mul(decimal.NewFromFloat(0.1))
// 	tokenPriceAtTime, err := decimal.NewFromString(req.TokenPriceAtTime)
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInvalidInput, fmt.Errorf("fail to token price at time string to decimal")))
// 	}

// 	getCompanyMsigInfoByNetwork, err := company_msig_info_repository.GetCompanyMsigInfoByNetwork(req.Network)
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get company msig info by network: %v", err)))
// 	}

// 	tx, err := types.DB.Begin()
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to start db transaction: %v", err)))
// 	}
// 	amount, err := decimal.NewFromString(req.Amount)
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrInternal, fmt.Errorf("fail to decimal new from string: %v", err)))
// 	}
// 	transactionRecord := models.TransactionRecord{
// 		UserUUID:  req.UserUuid,
// 		TxUUID:    txUuid,
// 		CreatedAt: time.Now(),
// 		TxHash:    "",
// 		Type:      "borrow",
// 		Amount:    amount,
// 		Status:    "verified",
// 	}
// 	err = repository.InsertTransactionRecord(tx, req.Network, req.Currency, &transactionRecord)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert transaction record: %v", err)))
// 	}

// 	companyFeeInfo, err := company_fee_info_repository.GetCompanyFeeByCurrency(req.Currency)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to get company fee info by currency: %v", err)))
// 	}

// 	borrowTransactionRecord := models.BorrowTransactionRecord{
// 		TxUUID:    txUuid,
// 		CreatedAt: now,
// 		// TODO: DB에서 network에 맞는 hot msig wallet 가져오기
// 		FromAddress:     getCompanyMsigInfoByNetwork.HotMsigAddress,
// 		ToAddress:       req.BorrowAddress,
// 		RequestedAmount: requestedAmount,
// 		ExecutedAmount:  requestedAmount.Sub(reserveAmount).Sub(companyFeeInfo.CurrentBorrowFee),
// 		BorrowBuffer:    reserveAmount,
// 		// 가스비 DB에서 network, currency로 get
// 		CompanyFee:       companyFeeInfo.CurrentBorrowFee,
// 		TxFee:            decimal.New(0, 0),
// 		TokenPriceAtTime: tokenPriceAtTime,
// 		HighValueReason:  req.HighValueReason,
// 	}
// 	err = repository.InsertBorrowTransactionRecord(tx, req.Network, req.Currency, &borrowTransactionRecord)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert withdraw transaction record: %v", err)))
// 	}

// 	msigTransactionQueue := models.MsigTransactionQueue{
// 		UserUUID:   req.UserUuid,
// 		TxUUID:     txUuid,
// 		TransferId: "",
// 		CreatedAt:  now,
// 		Network:    req.Network,
// 		Currency:   req.Currency,
// 		TxID:       "",
// 		TxType:     "borrow",
// 		// TODO: DB에서 network에 맞는 hot msig wallet 가져오기
// 		FromAddress:               getCompanyMsigInfoByNetwork.HotMsigAddress,
// 		ToAddress:                 req.BorrowAddress,
// 		RequestedAmount:           requestedAmount,
// 		TokenPriceAtTime:          tokenPriceAtTime,
// 		ApprovalStatus:            "verified",
// 		HighValueWithdrawalReason: req.HighValueReason,
// 	}
// 	err = repository.InsertMsigTransactionQueue(tx, &msigTransactionQueue)
// 	if err != nil {
// 		tx.Rollback()
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBQuery, fmt.Errorf("fail to insert msig transaction queue: %v", err)))
// 	}

// 	// admin에서 1차 허가 과정에서 code_post_preliminary_transfer DB 넣기 및 실행
// 	// 2차 허가 실행 후 code_post_on_chain_transfer 실행

// 	err = tx.Commit()
// 	if err != nil {
// 		return nil, errs.MapToGRPCError(errs.Wrap(errs.ErrDBTransaction, fmt.Errorf("fail to commit db transaction: %v", err)))
// 	}
// 	return &cvpb.PostUserBorrowRequestResponse{
// 		Result:     "valid",
// 		ReasonType: "",
// 		ReasonMsg:  "",
// 	}, nil
// }
