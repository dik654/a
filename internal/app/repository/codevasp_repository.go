package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"new-fm-go-rpc/internal/app/infrastructure/database"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/model"
)

// CodeVaspRepository는 CodeVASP 관련 데이터베이스 작업을 담당하는 구조체입니다.
type CodeVaspRepository struct {
	db     *database.Connection
	logger logger.Logger
}

// NewCodeVaspRepository는 새로운 CodeVaspRepository를 생성합니다.
func NewCodeVaspRepository(db *database.Connection, logger logger.Logger) (*CodeVaspRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("데이터베이스 연결이 nil입니다")
	}
	if logger == nil {
		return nil, fmt.Errorf("로거가 nil입니다")
	}

	return &CodeVaspRepository{
		db:     db,
		logger: logger,
	}, nil
}

// InsertVaspApiRequest는 CodeVASP API 요청 기록을 저장합니다.
func (r *CodeVaspRepository) InsertVaspApiRequest(ctx context.Context, req *model.VaspApiRequest) error {
	query := `
		INSERT INTO vasp_api_request_records (
			created_at, updated_at,
			request_origin, request_datetime,
			request_nonce, request_pubkey, request_remote_pubkey,
			request_signature, request_body, request_uri
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		now,
		now,
		req.RequestOrigin,
		req.RequestDatetime,
		req.RequestNonce,
		req.RequestPubKey,
		req.RequestRemotePubKey,
		req.RequestSignature,
		req.RequestBody,
		req.RequestURI,
	)

	if err != nil {
		r.logger.Error("CodeVASP API 요청 기록 저장 실패", err, map[string]interface{}{
			"request_origin": req.RequestOrigin,
		})
		return fmt.Errorf("CodeVASP API 요청 기록 저장 실패: %w", err)
	}

	return nil
}

// InsertVaspApiResponse는 CodeVASP API 응답 기록을 저장합니다.
func (r *CodeVaspRepository) InsertVaspApiResponse(ctx context.Context, resp *model.VaspApiResponse) error {
	query := `
		INSERT INTO vasp_api_response_records (
			created_at, updated_at,
			request_origin, request_datetime,
			request_nonce, request_pubkey, request_remote_pubkey,
			request_signature, request_body
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		now,
		now,
		resp.RequestOrigin,
		resp.RequestDatetime,
		resp.RequestNonce,
		resp.RequestPubKey,
		resp.RequestRemotePubKey,
		resp.RequestSignature,
		resp.ResponseBody,
	)

	if err != nil {
		r.logger.Error("CodeVASP API 응답 기록 저장 실패", err, map[string]interface{}{
			"request_origin": resp.RequestOrigin,
		})
		return fmt.Errorf("CodeVASP API 응답 기록 저장 실패: %w", err)
	}

	return nil
}

// UpsertVaspDepositRecord는 CodeVASP 입금 기록을 업서트합니다.
func (r *CodeVaspRepository) UpsertVaspDepositRecord(ctx context.Context, record *model.VaspDepositRecord) error {
	query := `
		INSERT INTO vasp_deposit_records (
			created_at, updated_at,
			transfer_id, originating_vasp, network, currency,
			from_address, to_address, amount,
			trade_currency, trade_price,
			verification_status, transfer_status,
			tx_id, vout,
			reason_type, reason_message
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			updated_at = VALUES(updated_at),
			verification_status = VALUES(verification_status),
			transfer_status = VALUES(transfer_status),
			tx_id = VALUES(tx_id),
			vout = VALUES(vout),
			reason_type = VALUES(reason_type),
			reason_message = VALUES(reason_message)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		now,
		now,
		record.TransferID,
		record.OriginatingVASP,
		record.Network,
		record.Currency,
		record.FromAddress,
		record.ToAddress,
		record.Amount,
		record.TradeCurrency,
		record.TradePrice,
		record.VerificationStatus,
		record.TransferStatus,
		record.TxID,
		record.Vout,
		record.ReasonType,
		record.ReasonMessage,
	)

	if err != nil {
		r.logger.Error("CodeVASP 입금 기록 업서트 실패", err, map[string]interface{}{
			"transfer_id": record.TransferID,
		})
		return fmt.Errorf("CodeVASP 입금 기록 업서트 실패: %w", err)
	}

	return nil
}

// UpsertVaspDepositRecordTx는 트랜잭션 내에서 CodeVASP 입금 기록을 업서트합니다.
func (r *CodeVaspRepository) UpsertVaspDepositRecordTx(ctx context.Context, tx *sql.Tx, record *model.VaspDepositRecord) error {
	query := `
		INSERT INTO vasp_deposit_records (
			created_at, updated_at,
			transfer_id, originating_vasp, network, currency,
			from_address, to_address, amount,
			trade_currency, trade_price,
			verification_status, transfer_status,
			tx_id, vout,
			reason_type, reason_message
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			updated_at = VALUES(updated_at),
			verification_status = VALUES(verification_status),
			transfer_status = VALUES(transfer_status),
			tx_id = VALUES(tx_id),
			vout = VALUES(vout),
			reason_type = VALUES(reason_type),
			reason_message = VALUES(reason_message)
	`

	now := time.Now()
	_, err := tx.ExecContext(ctx, query,
		now,
		now,
		record.TransferID,
		record.OriginatingVASP,
		record.Network,
		record.Currency,
		record.FromAddress,
		record.ToAddress,
		record.Amount,
		record.TradeCurrency,
		record.TradePrice,
		record.VerificationStatus,
		record.TransferStatus,
		record.TxID,
		record.Vout,
		record.ReasonType,
		record.ReasonMessage,
	)

	if err != nil {
		return fmt.Errorf("CodeVASP 입금 기록 업서트 실패: %w", err)
	}

	return nil
}

// GetVaspDepositRecordByTransferID는 transfer_id로 입금 기록을 조회합니다.
func (r *CodeVaspRepository) GetVaspDepositRecordByTransferID(ctx context.Context, transferID string) (*model.VaspDepositRecord, error) {
	query := `
		SELECT id, created_at, updated_at,
		       transfer_id, originating_vasp, network, currency,
		       from_address, to_address, amount,
		       trade_currency, trade_price,
		       verification_status, transfer_status,
		       tx_id, vout,
		       reason_type, reason_message
		FROM vasp_deposit_records
		WHERE transfer_id = ?
		LIMIT 1
	`

	var record model.VaspDepositRecord
	var txid, vout, reasonType, reasonMessage sql.NullString
	var tradeCurrency sql.NullString
	var tradePrice sql.NullString

	err := r.db.QueryRowContext(ctx, query, transferID).Scan(
		&record.ID,
		&record.CreatedAt,
		&record.UpdatedAt,
		&record.TransferID,
		&record.OriginatingVASP,
		&record.Network,
		&record.Currency,
		&record.FromAddress,
		&record.ToAddress,
		&record.Amount,
		&tradeCurrency,
		&tradePrice,
		&record.VerificationStatus,
		&record.TransferStatus,
		&txid,
		&vout,
		&reasonType,
		&reasonMessage,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("CodeVASP 입금 기록 조회 실패", err, map[string]interface{}{
			"transfer_id": transferID,
		})
		return nil, fmt.Errorf("CodeVASP 입금 기록 조회 실패: %w", err)
	}

	if txid.Valid {
		record.TxID = txid.String
	}
	if vout.Valid {
		record.Vout = vout.String
	}
	if reasonType.Valid {
		record.ReasonType = reasonType.String
	}
	if reasonMessage.Valid {
		record.ReasonMessage = reasonMessage.String
	}
	if tradeCurrency.Valid {
		record.TradeCurrency = tradeCurrency.String
	}
	if tradePrice.Valid {
		record.TradePrice.UnmarshalText([]byte(tradePrice.String))
	}

	return &record, nil
}

// GetVaspDepositRecordByTxID는 tx_id로 입금 기록을 조회합니다.
func (r *CodeVaspRepository) GetVaspDepositRecordByTxID(ctx context.Context, txid string) (*model.VaspDepositRecord, error) {
	query := `
		SELECT created_at, updated_at,
		       transfer_id, originating_vasp, network, currency,
		       from_address, to_address, amount,
		       trade_currency, trade_price,
		       verification_status, transfer_status,
		       tx_id, vout,
		       reason_type, reason_message
		FROM vasp_deposit_records
		WHERE tx_id = ?
		LIMIT 1
	`

	var record model.VaspDepositRecord
	var storedTxid, storedVout, reasonType, reasonMessage sql.NullString
	var tradeCurrency sql.NullString
	var tradePrice sql.NullString

	err := r.db.QueryRowContext(ctx, query, txid).Scan(
		&record.CreatedAt,
		&record.UpdatedAt,
		&record.TransferID,
		&record.OriginatingVASP,
		&record.Network,
		&record.Currency,
		&record.FromAddress,
		&record.ToAddress,
		&record.Amount,
		&tradeCurrency,
		&tradePrice,
		&record.VerificationStatus,
		&record.TransferStatus,
		&storedTxid,
		&storedVout,
		&reasonType,
		&reasonMessage,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			r.logger.Info("GetVaspDepositRecordByTxID: 레코드 없음", map[string]interface{}{
				"txid": txid,
			})
			return nil, nil
		}
		r.logger.Error("CodeVASP 입금 기록 조회 실패", err, map[string]interface{}{
			"txid": txid,
		})
		return nil, fmt.Errorf("CodeVASP 입금 기록 조회 실패: %w", err)
	}

	if storedTxid.Valid {
		record.TxID = storedTxid.String
	}
	if storedVout.Valid {
		record.Vout = storedVout.String
	}
	if reasonType.Valid {
		record.ReasonType = reasonType.String
	}
	if reasonMessage.Valid {
		record.ReasonMessage = reasonMessage.String
	}
	if tradeCurrency.Valid {
		record.TradeCurrency = tradeCurrency.String
	}
	if tradePrice.Valid {
		record.TradePrice.UnmarshalText([]byte(tradePrice.String))
	}

	return &record, nil
}

// UpsertVaspWithdrawRecord는 CodeVASP 출금 기록을 업서트합니다.
func (r *CodeVaspRepository) UpsertVaspWithdrawRecord(ctx context.Context, record *model.VaspWithdrawRecord) error {
	query := `
		INSERT INTO vasp_withdraw_records (
			created_at, updated_at,
			transfer_id, beneficiary_vasp, network, currency,
			from_address, to_address, amount,
			trade_currency, trade_price,
			verification_status, transfer_status,
			tx_id, vout,
			reason_type, reason_message
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			updated_at = VALUES(updated_at),
			verification_status = VALUES(verification_status),
			transfer_status = VALUES(transfer_status),
			tx_id = VALUES(tx_id),
			vout = VALUES(vout),
			reason_type = VALUES(reason_type),
			reason_message = VALUES(reason_message)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		now,
		now,
		record.TransferID,
		record.BeneficiaryVASP,
		record.Network,
		record.Currency,
		record.FromAddress,
		record.ToAddress,
		record.Amount,
		record.TradeCurrency,
		record.TradePrice,
		record.VerificationStatus,
		record.TransferStatus,
		record.TxID,
		record.Vout,
		record.ReasonType,
		record.ReasonMessage,
	)

	if err != nil {
		r.logger.Error("CodeVASP 출금 기록 업서트 실패", err, map[string]interface{}{
			"transfer_id": record.TransferID,
		})
		return fmt.Errorf("CodeVASP 출금 기록 업서트 실패: %w", err)
	}

	return nil
}

// GetVaspWithdrawRecordByTransferID는 transfer_id로 출금 기록을 조회합니다.
func (r *CodeVaspRepository) GetVaspWithdrawRecordByTransferID(ctx context.Context, transferID string) (*model.VaspWithdrawRecord, error) {
	query := `
		SELECT id, created_at, updated_at,
		       transfer_id, beneficiary_vasp, network, currency,
		       from_address, to_address, amount,
		       trade_currency, trade_price,
		       verification_status, transfer_status,
		       tx_id, vout,
		       reason_type, reason_message
		FROM vasp_withdraw_records
		WHERE transfer_id = ?
		LIMIT 1
	`

	var record model.VaspWithdrawRecord
	var txid, vout, reasonType, reasonMessage sql.NullString
	var tradeCurrency sql.NullString
	var tradePrice sql.NullString

	err := r.db.QueryRowContext(ctx, query, transferID).Scan(
		&record.ID,
		&record.CreatedAt,
		&record.UpdatedAt,
		&record.TransferID,
		&record.BeneficiaryVASP,
		&record.Network,
		&record.Currency,
		&record.FromAddress,
		&record.ToAddress,
		&record.Amount,
		&tradeCurrency,
		&tradePrice,
		&record.VerificationStatus,
		&record.TransferStatus,
		&txid,
		&vout,
		&reasonType,
		&reasonMessage,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("CodeVASP 출금 기록 조회 실패", err, map[string]interface{}{
			"transfer_id": transferID,
		})
		return nil, fmt.Errorf("CodeVASP 출금 기록 조회 실패: %w", err)
	}

	if txid.Valid {
		record.TxID = txid.String
	}
	if vout.Valid {
		record.Vout = vout.String
	}
	if reasonType.Valid {
		record.ReasonType = reasonType.String
	}
	if reasonMessage.Valid {
		record.ReasonMessage = reasonMessage.String
	}
	if tradeCurrency.Valid {
		record.TradeCurrency = tradeCurrency.String
	}
	if tradePrice.Valid {
		record.TradePrice.UnmarshalText([]byte(tradePrice.String))
	}

	return &record, nil
}

// GetVaspWithdrawRecordByTxID는 txid로 출금 기록을 조회합니다.
func (r *CodeVaspRepository) GetVaspWithdrawRecordByTxID(ctx context.Context, txid string) (*model.VaspWithdrawRecord, error) {
	query := `
		SELECT id, created_at, updated_at,
		       transfer_id, beneficiary_vasp, network, currency,
		       from_address, to_address, amount,
		       trade_currency, trade_price,
		       verification_status, transfer_status,
		       tx_id, vout,
		       reason_type, reason_message
		FROM vasp_withdraw_records
		WHERE tx_id = ?
		LIMIT 1
	`

	var record model.VaspWithdrawRecord
	var storedTxid, storedVout, reasonType, reasonMessage sql.NullString
	var tradeCurrency sql.NullString
	var tradePrice sql.NullString

	err := r.db.QueryRowContext(ctx, query, txid).Scan(
		&record.ID,
		&record.CreatedAt,
		&record.UpdatedAt,
		&record.TransferID,
		&record.BeneficiaryVASP,
		&record.Network,
		&record.Currency,
		&record.FromAddress,
		&record.ToAddress,
		&record.Amount,
		&tradeCurrency,
		&tradePrice,
		&record.VerificationStatus,
		&record.TransferStatus,
		&storedTxid,
		&storedVout,
		&reasonType,
		&reasonMessage,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Error("CodeVASP 출금 기록 조회 실패", err, map[string]interface{}{
			"txid": txid,
		})
		return nil, fmt.Errorf("CodeVASP 출금 기록 조회 실패: %w", err)
	}

	if storedTxid.Valid {
		record.TxID = storedTxid.String
	}
	if storedVout.Valid {
		record.Vout = storedVout.String
	}
	if reasonType.Valid {
		record.ReasonType = reasonType.String
	}
	if reasonMessage.Valid {
		record.ReasonMessage = reasonMessage.String
	}
	if tradeCurrency.Valid {
		record.TradeCurrency = tradeCurrency.String
	}
	if tradePrice.Valid {
		record.TradePrice.UnmarshalText([]byte(tradePrice.String))
	}

	return &record, nil
}

// ExtractAccountNumber는 IVMS101 payload에서 accountNumber를 추출합니다.
func ExtractAccountNumber(payload map[string]interface{}) (string, error) {
	ivms101, ok := payload["ivms101"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("ivms101 키가 없거나 맵이 아닙니다")
	}

	beneficiary, ok := ivms101["Beneficiary"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("Beneficiary 키가 없거나 맵이 아닙니다")
	}

	accountNumbers, ok := beneficiary["accountNumber"].([]interface{})
	if !ok {
		return "", fmt.Errorf("accountNumber 키가 없거나 배열이 아닙니다")
	}

	if len(accountNumbers) == 0 {
		return "", fmt.Errorf("accountNumber 배열이 비어있습니다")
	}

	accountNumber, ok := accountNumbers[0].(string)
	if !ok {
		return "", fmt.Errorf("accountNumber가 문자열이 아닙니다")
	}

	return accountNumber, nil
}

// ParseIVMS101Payload는 payload를 IVMS101 구조체로 파싱합니다.
func ParseIVMS101Payload(payloadBytes []byte) (*model.IVMS101Payload, error) {
	var payload model.IVMS101Payload
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil, fmt.Errorf("IVMS101 payload 파싱 실패: %w", err)
	}
	return &payload, nil
}
