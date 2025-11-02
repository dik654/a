package multisig

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"math/big"
	"strconv"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	filbig "github.com/filecoin-project/go-state-types/big"
	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
	filcrypto "github.com/filecoin-project/go-state-types/crypto"
	lotuschaintypes "github.com/filecoin-project/lotus/chain/types"
	cbg "github.com/whyrusleeping/cbor-gen"

	"new-fm-go-rpc/internal/app/infrastructure/filecoin_rpc"
	"new-fm-go-rpc/internal/app/infrastructure/kms"
	"new-fm-go-rpc/internal/app/infrastructure/logger"
	"new-fm-go-rpc/internal/app/repository"
)

// FilecoinMultisigService는 Filecoin 멀티시그 트랜잭션 생성 서비스입니다.
type FilecoinMultisigService struct {
	logger                logger.Logger
	filecoinRPCClient     *filecoin_rpc.FilecoinRPCClient
	filecoinKMSSigner     *kms.FilecoinKMSSigner
	companyMsigRepository *repository.CompanyMsigRepository
	subAdminKeyID         string // SUB_AWS_KEY_ID (Propose용)
	mainAdminKeyID        string // MAIN_AWS_KEY_ID (Approve용)
}

// NewFilecoinMultisigService는 새로운 Filecoin Multisig Service를 생성합니다.
func NewFilecoinMultisigService(
	logger logger.Logger,
	filecoinRPCClient *filecoin_rpc.FilecoinRPCClient,
	filecoinKMSSigner *kms.FilecoinKMSSigner,
	companyMsigRepository *repository.CompanyMsigRepository,
	subAdminKeyID string,
	mainAdminKeyID string,
) (*FilecoinMultisigService, error) {
	if filecoinRPCClient == nil {
		return nil, fmt.Errorf("Filecoin RPC 클라이언트가 nil입니다")
	}
	if filecoinKMSSigner == nil {
		return nil, fmt.Errorf("Filecoin KMS Signer가 nil입니다")
	}
	if companyMsigRepository == nil {
		return nil, fmt.Errorf("CompanyMsigRepository가 nil입니다")
	}
	if subAdminKeyID == "" || mainAdminKeyID == "" {
		return nil, fmt.Errorf("Admin Key ID가 설정되지 않았습니다")
	}

	return &FilecoinMultisigService{
		logger:                logger,
		filecoinRPCClient:     filecoinRPCClient,
		filecoinKMSSigner:     filecoinKMSSigner,
		companyMsigRepository: companyMsigRepository,
		subAdminKeyID:         subAdminKeyID,
		mainAdminKeyID:        mainAdminKeyID,
	}, nil
}

// CreateProposeTransaction은 Filecoin Propose 트랜잭션을 생성합니다.
// 참고: _hint/internal/filecoin/blockchain/hot_multisig/msig_propose_just_send.go
func (s *FilecoinMultisigService) CreateProposeTransaction(
	ctx context.Context,
	network, currency, toAddress, amount string,
) (string, error) {
	s.logger.Info("Filecoin Propose 트랜잭션 생성 시작", map[string]interface{}{
		"network":    network,
		"currency":   currency,
		"to_address": toAddress,
		"amount":     amount,
	})

	// 1. CompanyMsigInfo 조회
	companyMsigInfo, err := s.companyMsigRepository.GetByNetwork(ctx, network)
	if err != nil {
		return "", fmt.Errorf("회사 멀티시그 정보 조회 실패: %w", err)
	}

	// 2. Propose 관리자 주소로부터 Nonce 조회
	proposeAdminAddress := companyMsigInfo.ProposeAdminAddress
	nonce, err := s.filecoinRPCClient.MpoolGetNonce(ctx, proposeAdminAddress)
	if err != nil {
		return "", fmt.Errorf("Nonce 조회 실패: %w", err)
	}

	// 3. Multisig Propose 메시지 파라미터 생성
	proposeParamsBytes, err := createProposeParams(toAddress, amount)
	if err != nil {
		return "", fmt.Errorf("Propose 파라미터 생성 실패: %w", err)
	}
	proposeParams := base64.StdEncoding.EncodeToString(proposeParamsBytes)

	// 4. 메시지 생성
	msg := filecoin_rpc.RPCMessage{
		From:       proposeAdminAddress,
		To:         companyMsigInfo.HotMsigAddress,
		Value:      "0", // Propose 자체는 0 FIL
		Method:     2,   // builtin.MethodsMultisig.Propose
		Params:     proposeParams,
		GasLimit:   0,
		GasFeeCap:  "0",
		GasPremium: "0",
	}

	// 5. 가스 추정
	gasEstimate, err := s.filecoinRPCClient.GasEstimateMessageGas(ctx, msg)
	if err != nil {
		return "", fmt.Errorf("가스 추정 실패: %w", err)
	}

	// 6. 가스 값 설정
	gasFeeCap, err := parseStringToBigInt(gasEstimate.GasFeeCap)
	if err != nil {
		return "", fmt.Errorf("GasFeeCap 파싱 실패: %w", err)
	}
	gasPremium, err := parseStringToBigInt(gasEstimate.GasPremium)
	if err != nil {
		return "", fmt.Errorf("GasPremium 파싱 실패: %w", err)
	}

	// 7. 서명용 메시지 생성
	signMsg := &filecoin_rpc.Message{
		From:       proposeAdminAddress,
		To:         companyMsigInfo.HotMsigAddress,
		Value:      "0",
		Method:     2,
		Params:     proposeParams,
		GasLimit:   gasEstimate.GasLimit,
		GasFeeCap:  gasFeeCap.String(),
		GasPremium: gasPremium.String(),
		Nonce:      nonce,
	}

	// 8. KMS로 서명 (ToStorageBlock + KMS Sign)
	s.logger.Info("Propose 트랜잭션 KMS 서명 시작", map[string]interface{}{
		"key_id": s.subAdminKeyID,
	})

	signedMsg, err := s.signMessageWithKMS(signMsg, s.subAdminKeyID)
	if err != nil {
		return "", fmt.Errorf("KMS 서명 실패: %w", err)
	}

	s.logger.Info("Propose 트랜잭션 KMS 서명 완료", nil)

	// 9. SignedMessage를 체인에 푸시
	txCID, err := s.filecoinRPCClient.MpoolPush(ctx, signedMsg)
	if err != nil {
		return "", fmt.Errorf("트랜잭션 푸시 실패: %w", err)
	}

	s.logger.Info("Filecoin Propose 트랜잭션 생성 완료", map[string]interface{}{
		"tx_cid": txCID,
	})

	return txCID, nil
}

// CreateApproveTransaction은 Filecoin Approve 트랜잭션을 생성합니다.
// 참고: _hint/internal/filecoin/blockchain/hot_multisig/msig_approve.go
func (s *FilecoinMultisigService) CreateApproveTransaction(
	ctx context.Context,
	network, currency, txID string,
) (string, error) {
	s.logger.Info("Filecoin Approve 트랜잭션 생성 시작", map[string]interface{}{
		"network":  network,
		"currency": currency,
		"tx_id":    txID,
	})

	// 1. CompanyMsigInfo 조회
	companyMsigInfo, err := s.companyMsigRepository.GetByNetwork(ctx, network)
	if err != nil {
		return "", fmt.Errorf("회사 멀티시그 정보 조회 실패: %w", err)
	}

	// 2. Approve 관리자 주소로부터 Nonce 조회
	approveAdminAddress := companyMsigInfo.ApproveAdminAddress
	nonce, err := s.filecoinRPCClient.MpoolGetNonce(ctx, approveAdminAddress)
	if err != nil {
		return "", fmt.Errorf("Nonce 조회 실패: %w", err)
	}

	// 3. TxID를 uint64로 변환
	approveTxID, err := strconv.ParseUint(txID, 10, 64)
	if err != nil {
		return "", fmt.Errorf("TxID 파싱 실패: %w", err)
	}

	// 4. Multisig Approve 메시지 파라미터 생성
	approveParamsBytes, err := createApproveParams(approveTxID)
	if err != nil {
		return "", fmt.Errorf("Approve 파라미터 생성 실패: %w", err)
	}
	approveParams := base64.StdEncoding.EncodeToString(approveParamsBytes)

	// 5. 메시지 생성
	msg := filecoin_rpc.RPCMessage{
		From:       approveAdminAddress,
		To:         companyMsigInfo.HotMsigAddress,
		Value:      "0",
		Method:     3, // builtin.MethodsMultisig.Approve
		Params:     approveParams,
		GasLimit:   0,
		GasFeeCap:  "0",
		GasPremium: "0",
	}

	// 6. 가스 추정
	gasEstimate, err := s.filecoinRPCClient.GasEstimateMessageGas(ctx, msg)
	if err != nil {
		return "", fmt.Errorf("가스 추정 실패: %w", err)
	}

	// 7. 가스 값 1.3배 증가 (안전 마진)
	gasFeeCap, err := parseStringToBigInt(gasEstimate.GasFeeCap)
	if err != nil {
		return "", fmt.Errorf("GasFeeCap 파싱 실패: %w", err)
	}
	gasPremium, err := parseStringToBigInt(gasEstimate.GasPremium)
	if err != nil {
		return "", fmt.Errorf("GasPremium 파싱 실패: %w", err)
	}

	// 1.3배 증가
	multiplier := big.NewInt(13)
	divisor := big.NewInt(10)
	gasFeeCap.Mul(gasFeeCap, multiplier)
	gasFeeCap.Div(gasFeeCap, divisor)
	gasPremium.Mul(gasPremium, multiplier)
	gasPremium.Div(gasPremium, divisor)

	adjustedGasLimit := int64(float64(gasEstimate.GasLimit) * 1.3)

	// 8. 서명용 메시지 생성
	signMsg := &filecoin_rpc.Message{
		From:       approveAdminAddress,
		To:         companyMsigInfo.HotMsigAddress,
		Value:      "0",
		Method:     3,
		Params:     approveParams,
		GasLimit:   adjustedGasLimit,
		GasFeeCap:  gasFeeCap.String(),
		GasPremium: gasPremium.String(),
		Nonce:      nonce,
	}

	// 9. KMS로 서명 (ToStorageBlock + KMS Sign)
	s.logger.Info("Approve 트랜잭션 KMS 서명 시작", map[string]interface{}{
		"key_id": s.mainAdminKeyID,
	})

	signedMsg, err := s.signMessageWithKMS(signMsg, s.mainAdminKeyID)
	if err != nil {
		return "", fmt.Errorf("KMS 서명 실패: %w", err)
	}

	s.logger.Info("Approve 트랜잭션 KMS 서명 완료", nil)

	// 10. SignedMessage를 체인에 푸시
	txCID, err := s.filecoinRPCClient.MpoolPush(ctx, signedMsg)
	if err != nil {
		return "", fmt.Errorf("트랜잭션 푸시 실패: %w", err)
	}

	s.logger.Info("Filecoin Approve 트랜잭션 생성 완료", map[string]interface{}{
		"tx_cid": txCID,
	})

	return txCID, nil
}

// parseStringToBigInt는 문자열을 big.Int로 변환합니다.
func parseStringToBigInt(s string) (*big.Int, error) {
	bi := new(big.Int)
	_, success := bi.SetString(s, 10)
	if !success {
		return nil, fmt.Errorf("문자열을 big.Int로 변환 실패: %s", s)
	}
	return bi, nil
}

// base64EncodeSignature는 서명을 base64로 인코딩합니다.
func base64EncodeSignature(sig []byte) string {
	return base64.StdEncoding.EncodeToString(sig)
}

// serializeParams는 CBOR 마샬러를 직렬화합니다.
func serializeParams(i cbg.CBORMarshaler) ([]byte, error) {
	buf := new(bytes.Buffer)
	if err := i.MarshalCBOR(buf); err != nil {
		return nil, fmt.Errorf("CBOR 직렬화 실패: %w", err)
	}
	return buf.Bytes(), nil
}

// createProposeParams는 Propose 트랜잭션 파라미터를 생성합니다.
func createProposeParams(toAddress, amount string) ([]byte, error) {
	// 주소 파싱
	to, err := address.NewFromString(toAddress)
	if err != nil {
		return nil, fmt.Errorf("to 주소 파싱 실패: %w", err)
	}

	// Amount를 Filecoin big.Int로 변환
	amountBig, err := filbig.FromString(amount)
	if err != nil {
		return nil, fmt.Errorf("amount 파싱 실패: %w", err)
	}

	// ProposeParams 생성
	params := &multisig.ProposeParams{
		To:     to,
		Value:  abi.TokenAmount(amountBig),
		Method: abi.MethodNum(0), // 0 = Send (단순 전송)
		Params: nil,               // 단순 전송이므로 nil
	}

	// CBOR 직렬화
	return serializeParams(params)
}

// createApproveParams는 Approve 트랜잭션 파라미터를 생성합니다.
func createApproveParams(txID uint64) ([]byte, error) {
	params := &multisig.TxnIDParams{
		ID: multisig.TxnID(txID),
	}

	// CBOR 직렬화
	return serializeParams(params)
}

// convertToLotusMessage는 filecoin_rpc.Message를 lotuschaintypes.Message로 변환합니다.
func convertToLotusMessage(msg *filecoin_rpc.Message) (*lotuschaintypes.Message, error) {
	// From 주소 파싱
	from, err := address.NewFromString(msg.From)
	if err != nil {
		return nil, fmt.Errorf("From 주소 파싱 실패: %w", err)
	}

	// To 주소 파싱
	to, err := address.NewFromString(msg.To)
	if err != nil {
		return nil, fmt.Errorf("To 주소 파싱 실패: %w", err)
	}

	// Value 파싱
	value, err := filbig.FromString(msg.Value)
	if err != nil {
		return nil, fmt.Errorf("Value 파싱 실패: %w", err)
	}

	// GasFeeCap 파싱
	gasFeeCap, err := filbig.FromString(msg.GasFeeCap)
	if err != nil {
		return nil, fmt.Errorf("GasFeeCap 파싱 실패: %w", err)
	}

	// GasPremium 파싱
	gasPremium, err := filbig.FromString(msg.GasPremium)
	if err != nil {
		return nil, fmt.Errorf("GasPremium 파싱 실패: %w", err)
	}

	// Params 디코딩 (base64 -> []byte)
	params, err := base64.StdEncoding.DecodeString(msg.Params)
	if err != nil {
		return nil, fmt.Errorf("Params 디코딩 실패: %w", err)
	}

	// Lotus Message 생성
	lotusMsg := &lotuschaintypes.Message{
		From:       from,
		To:         to,
		Value:      abi.TokenAmount(value),
		Method:     abi.MethodNum(msg.Method),
		Params:     params,
		GasLimit:   msg.GasLimit,
		GasFeeCap:  abi.TokenAmount(gasFeeCap),
		GasPremium: abi.TokenAmount(gasPremium),
		Nonce:      msg.Nonce,
	}

	return lotusMsg, nil
}

// signMessageWithKMS는 메시지를 KMS로 서명하고 SignedMessage를 생성합니다.
func (s *FilecoinMultisigService) signMessageWithKMS(
	msg *filecoin_rpc.Message,
	keyID string,
) (*filecoin_rpc.SignedMessage, error) {
	// 1. RPC Message를 Lotus Message로 변환
	lotusMsg, err := convertToLotusMessage(msg)
	if err != nil {
		return nil, fmt.Errorf("메시지 변환 실패: %w", err)
	}

	// 2. ToStorageBlock()로 CID 계산
	blk, err := lotusMsg.ToStorageBlock()
	if err != nil {
		return nil, fmt.Errorf("ToStorageBlock 실패: %w", err)
	}
	msgCID := blk.Cid().Bytes()

	s.logger.Debug("메시지 CID 계산 완료", map[string]interface{}{
		"cid_length": len(msgCID),
	})

	// 3. KMS로 서명
	signature, err := s.filecoinKMSSigner.SignMessage(keyID, msgCID)
	if err != nil {
		return nil, fmt.Errorf("KMS 서명 실패: %w", err)
	}

	// 4. SignedMessage 생성
	signedMsg := &filecoin_rpc.SignedMessage{
		Message: *msg,
		Signature: filecoin_rpc.Signature{
			Type: int(signature.Type),
			Data: base64.StdEncoding.EncodeToString(signature.Data),
		},
	}

	return signedMsg, nil
}

// convertFilecoinSignatureToRPC는 Filecoin Signature를 RPC Signature로 변환합니다.
func convertFilecoinSignatureToRPC(sig filcrypto.Signature) filecoin_rpc.Signature {
	return filecoin_rpc.Signature{
		Type: int(sig.Type),
		Data: base64.StdEncoding.EncodeToString(sig.Data),
	}
}
