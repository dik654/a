package handler

import (
	"context"
	"encoding/json"
	"fm-go-rpc/internal/codevasp/repository"
	queue_models "fm-go-rpc/internal/queue/models"
	queue_repository "fm-go-rpc/internal/queue/repository"
	web_facade_application "fm-go-rpc/internal/web_facade/application"
	"fm-go-rpc/internal/web_facade/models"
	company_fee_info_repository "fm-go-rpc/internal/web_facade/repository/company_fee_info"
	supported_asset_repository "fm-go-rpc/internal/web_facade/repository/supported_assets"
	transaction_records_repository "fm-go-rpc/internal/web_facade/repository/transaction_records"
	user_wallet_address_info_repository "fm-go-rpc/internal/web_facade/repository/user_wallet_address_info"
	cvpb "fm-go-rpc/pkg/code_vasp"
	"fm-go-rpc/types"
	"fm-go-rpc/utils"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func (s *CodeVaspServer) CodePostOnChainTransfer(ctx context.Context, req *cvpb.CodePostOnChainTransferRequest) (*cvpb.CodePostOnChainTransferResponse, error) {
	fmt.Println(req)
	// 자산 이전 결과(txid) 전송
	// repository.InsertVaspApiRequestRecord()
	tx, err := types.DB.Begin()
	if err != nil {
		tx.Rollback()
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}
	// 1. 요청으로 전달된 데이터 중 transferId에 해당하는 자산 이전 정보를 찾기
	vaspDepositRecord, err := repository.GetVaspDepositRecordByTransferId(req.TransferId)
	if err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed2:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}
	if vaspDepositRecord == nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed3:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN_TRANSFER_ID"), nil
	} else {
		switch vaspDepositRecord.TxID {
		// 새로 추가하는 경우
		case "":
			// vasp deposit record에 기록
			vaspDepositRecord.UpdatedAt = time.Now()
			vaspDepositRecord.TransferStatus = "pending"
			vaspDepositRecord.TxID = req.Txid
			// TODO: view.GetTransactionByHash(txId)으로 from, to, amount 확실한지 확인
			err := repository.UpsertVaspDepositRecord(tx, vaspDepositRecord)
			if err != nil {
				tx.Rollback()
				fmt.Println("[ERROR] InsertTransactionRecord failed3:", err)
				return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
			}
		case req.Txid:
			// 중복요청시 종료
			return &cvpb.CodePostOnChainTransferResponse{
				TransferId: req.TransferId,
				Result:     "normal",
			}, nil
		default:
			// txId 변경요청시 에러처리
			tx.Rollback()
			return onchainTransferInvalidResp(req.TransferId, "TXID_ALREADY_EXISTS"), nil
		}
	}

	// 3. db insert
	now := time.Now()
	txUuid := utils.GenerateUUIDv4()
	companyFeeInfo, err := company_fee_info_repository.GetCompanyFeeByCurrency(vaspDepositRecord.Currency)
	if companyFeeInfo == nil || err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed4:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 토큰 받는 유저주소(to) 정보 가져오기
	userRecord, err := user_wallet_address_info_repository.GetCurrencyAndUserUuidByAddress(vaspDepositRecord.ToAddress)
	if err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed5:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// transaction record 저장
	transactionRecord := models.TransactionRecord{
		TxUUID:    txUuid,
		UserUUID:  userRecord.UserUuid,
		CreatedAt: time.Now(),
		TxHash:    req.Txid,
		Type:      "deposit",
		Amount:    vaspDepositRecord.Amount,
		Status:    "pending",
	}
	err = transaction_records_repository.InsertTransactionRecord(ctx, tx, vaspDepositRecord.Network, vaspDepositRecord.Currency, &transactionRecord)
	if err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed5:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// deposit transaction record 저장
	depositTransactionRecord := models.DepositTransactionRecord{
		TxUUID:          txUuid,
		CreatedAt:       now,
		TransferID:      req.TransferId,
		FromAddress:     vaspDepositRecord.FromAddress,
		ToAddress:       vaspDepositRecord.ToAddress,
		RequestedAmount: vaspDepositRecord.Amount,
		ExecutedAmount:  vaspDepositRecord.Amount.Sub(companyFeeInfo.CurrentDepositFee),
		// 회사 지정 고정 fee
		CompanyFee: companyFeeInfo.CurrentDepositFee,
		// 실제 tx fee
		TxFee:      decimal.New(0, 0),
		TradePrice: vaspDepositRecord.TradePrice,
	}
	err = transaction_records_repository.InsertDepositTransactionRecord(tx, vaspDepositRecord.Network, vaspDepositRecord.Currency, &depositTransactionRecord)
	if err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed6:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// TODO: 실제 kms에 입금되었는지 확인 필요
	// 4. code쪽에서 유저 kms 지갑으로 토큰을 보냈으므로 콜드 월렛으로 전송 요청
	txVariables := map[string]interface{}{
		"transferId": req.TransferId,
		"txUuid":     txUuid,
		"network":    vaspDepositRecord.Network,
		"currency":   vaspDepositRecord.Currency,
		"tradePrice": vaspDepositRecord.TradePrice,
	}
	txVariablesJSON, err := json.Marshal(txVariables)
	if err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed7:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	supportedAssetInfo, err := supported_asset_repository.GetSupportedAsset(ctx, vaspDepositRecord.Network, vaspDepositRecord.Currency)
	if err != nil {
		fmt.Println("[ERROR] InsertTransactionRecord failed8:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// 트랜잭션 메세지 생성
	txMessage, err := web_facade_application.UserPoolDepositTransaction(
		ctx,
		userRecord.UserUuid,
		vaspDepositRecord.Network,
		vaspDepositRecord.Currency,
		// TODO: 1이 1개라면 Shift 처리
		// TODO: 10^18이라면 vaspDepositRecord.Amount 그대로
		// API 단에서는 자연수 단위로 처리하므로 decimals만큼 이동
		vaspDepositRecord.Amount.Shift(supportedAssetInfo.Decimals).String())
	if err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed9:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}

	// payload := queue_models.TaskPayload{
	// 	Op:       queue_models.TaskLpPoolDeposit,
	// 	UserUUID: userRecord.UserUuid,
	// 	Network:  vaspDepositRecord.Network,
	// 	Currency: vaspDepositRecord.Currency,
	// 	Amount:   vaspDepositRecord.Amount.Shift(supportedAssetInfo.Decimals).String(),
	// }

	// 입금 확인
	err = queue_repository.InsertSyncerTask(
		ctx,
		tx,
		uint8(queue_models.LpPoolDeposit),
		vaspDepositRecord.Network,
		vaspDepositRecord.Currency,
		txUuid,
		txMessage,
		string(txVariablesJSON),
	)
	if err != nil {
		tx.Rollback()
		fmt.Println("[ERROR] InsertTransactionRecord failed10:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}
	err = tx.Commit()
	if err != nil {
		fmt.Println("[ERROR] InsertTransactionRecord failed11:", err)
		return onchainTransferInvalidResp(req.TransferId, "UNKNOWN"), nil
	}
	return &cvpb.CodePostOnChainTransferResponse{
		TransferId: req.TransferId,
		Result:     "normal",
	}, nil
}

func onchainTransferInvalidResp(transferId, reasonType string) *cvpb.CodePostOnChainTransferResponse {
	return &cvpb.CodePostOnChainTransferResponse{
		TransferId: transferId,
		Result:     "error",
		ReasonType: wrapperspb.String(reasonType),
	}
}
