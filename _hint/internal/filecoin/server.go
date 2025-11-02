package filecoinserver

// import (
// 	"bytes"
// 	"context"
// 	"fmt"
// 	"os"
// 	"strconv"

// 	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query"
// 	"github.com/KimDaeikk/fm-go-rpc/internal/filecoinserver/query/models"
// 	fmpb "github.com/KimDaeikk/fm-go-rpc/pkg/filmountain"
// 	"github.com/filecoin-project/go-state-types/builtin/v8/multisig"
// )

// type FilecoinServer struct {
// 	fmpb.FilecoinServiceServer
// }

// // -=-=-=-=-=-=-=-=-=-=-=-=-=-=- KMS -=-=-=-=-=-=-=-=-=-=-=-=-=-=-

// func (s *FilecoinServer) GenerateKey(ctx context.Context, req *fmpb.GenerateKeyRequest) (*fmpb.GenerateKeyResponse, error) {
// 	keyId, err := DescribeKey(req.UserId)
// 	if keyId != "" && err == nil {
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "이미 존재하는 키입니다",
// 			Success: false,
// 		}, fmt.Errorf("aws kms key alias already exist")
// 	}

// 	keyId, err = CreateKey()
// 	if err != nil {
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(0)",
// 			Success: false,
// 		}, fmt.Errorf("error create aws kms key: %v", err)
// 	}

// 	err = AliasKey(keyId, req.UserId)
// 	if err != nil {
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(1)",
// 			Success: false,
// 		}, fmt.Errorf("error alias aws key: %v", err)
// 	}

// 	derPublicKey, err := GetPublicKey(keyId)
// 	if err != nil {
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(2)",
// 			Success: false,
// 		}, fmt.Errorf("error to get public key: %v", err)
// 	}

// 	f1Address, err := PublicKeyToF1Address(derPublicKey)
// 	if err != nil {
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(3)",
// 			Success: false,
// 		}, fmt.Errorf("error to get public key: %v", err)
// 	}

// 	userId64, err := strconv.ParseInt(req.UserId, 10, 64) // 문자열을 32비트 정수로 변환
// 	if err != nil {
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(4)",
// 			Success: false,
// 		}, fmt.Errorf("fail to parse user id string to int64: %v", err)
// 	}

// 	userId := int(userId64)
// 	updateWallet := &models.Wallet{
// 		UserID:    &userId, // 업데이트할 user_id (WHERE 조건)
// 		KeyID:     &keyId,
// 		F1Address: &f1Address,
// 		// KeyID와 F1Address는 업데이트하지 않음 (NULL로 설정)
// 	}
// 	err = query.UpdateWalletDetails(updateWallet)
// 	if err != nil {
// 		return &fmpb.GenerateKeyResponse{
// 			Message: "키 생성에 실패하였습니다(5)",
// 			Success: false,
// 		}, fmt.Errorf("error to update: %v", err)
// 	}

// 	return &fmpb.GenerateKeyResponse{
// 		Message: "키가 성공적으로 생성되었습니다",
// 		Success: true,
// 	}, nil
// }

// func (s *FilecoinServer) DeleteKey(ctx context.Context, req *fmpb.DeleteKeyRequest) (*fmpb.DeleteKeyResponse, error) {
// 	success, err := DeleteKey(req.KeyId)
// 	if err != nil {
// 		return &fmpb.DeleteKeyResponse{
// 			Message: "키 삭제에 실패하였습니다",
// 			Success: false,
// 		}, fmt.Errorf("error delete aws kms key: %v", err)
// 	}

// 	return &fmpb.DeleteKeyResponse{
// 		Message: "키 삭제가 예약되었습니다",
// 		Success: success,
// 	}, nil
// }

// func (s *FilecoinServer) GetF1Address(ctx context.Context, req *fmpb.GetF1AddressRequest) (*fmpb.GetF1AddressResponse, error) {
// 	derPublicKey, err := GetPublicKey(req.KeyId)
// 	if err != nil {
// 		return &fmpb.GetF1AddressResponse{
// 			Message: "Filecoin 주소 변환에 실패하였습니다",
// 			Success: false,
// 		}, fmt.Errorf("error to get public key: %v", err)
// 	}

// 	f1Address, err := PublicKeyToF1Address(derPublicKey)
// 	fmt.Println(f1Address)
// 	if err != nil {
// 		return &fmpb.GetF1AddressResponse{}, fmt.Errorf("error to get f1 address: %v", err)
// 	}

// 	return &fmpb.GetF1AddressResponse{
// 		Message: "Filecoin 주소 변환에 성공하였습니다",
// 		Success: false,
// 	}, nil
// }

// // -=-=-=-=-=-=-=-=-=-=-=-=-=-=- FEVM -=-=-=-=-=-=-=-=-=-=-=-=-=-=-
// // - function -
// func (s *FilecoinServer) LotusSend(ctx context.Context, req *fmpb.LotusSendRequest) (*fmpb.LotusSendResponse, error) {
// 	message, messageCID, err := JustSendMessage(req.FromF1Address, req.ToAddress, req.Amount)
// 	if err != nil {
// 		return &fmpb.LotusSendResponse{}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := SignMessage(req.FromKeyId, message, messageCID)
// 	if err != nil {
// 		return &fmpb.LotusSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.LotusSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.LotusSendResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) UserPoolDeposit(ctx context.Context, req *fmpb.UserPoolDepositRequest) (*fmpb.UserPoolDepositResponse, error) {
// 	amount := RemoveDotFromNumberString(req.Amount)
// 	message, messageCID, err := UserPoolDepositMessage(req.FromF1Address, amount)
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := SignMessage(req.FromKeyId, message, messageCID)
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	// TODO status
// 	// query.Insert

// 	liquidId, err := strconv.ParseInt(req.LiquidId, 10, 64) // 문자열을 32비트 정수로 변환
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to parse user id string to int64: %v", err)
// 	}

// 	status := "입금완료"

// 	updateLiquidityTx := &models.LiquidityTx{
// 		LiquidID:  liquidId,
// 		Status:    &status,
// 		FilAmount: &req.Amount,
// 		TxMessage: &txCID,
// 	}
// 	err = query.UpdateLiquidityTxDetails(updateLiquidityTx)
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to update liquidity tx: %v", err)
// 	}

// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to get user id from liquid id: %v", err)
// 	}

// 	userId64, err := strconv.ParseInt(req.UserId, 10, 64) // 문자열을 32비트 정수로 변환
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to parse user id string to int64: %v", err)
// 	}

// 	userId := int(userId64)

// 	updateLiquidityInfo := &models.LiquidityInfo{
// 		UserID: &userId,
// 	}
// 	err = query.UpdateLiquidityInfoDetails(updateLiquidityInfo, req.Amount, "0")
// 	if err != nil {
// 		return &fmpb.UserPoolDepositResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to update liquidity info: %v", err)
// 	}

// 	return &fmpb.UserPoolDepositResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// // - view -
// func (s *FilecoinServer) UserPoolGetZfilBalance(ctx context.Context, req *fmpb.UserPoolBalanceOfRequest) (*fmpb.UserPoolBalanceOfResponse, error) {
// 	balance, err := UserPoolBalanceOf(req.FromF1Address)
// 	if err != nil {
// 		return &fmpb.UserPoolBalanceOfResponse{
// 			Success: false,
// 			Balance: "",
// 		}, fmt.Errorf("error to get user zfil balance: %v", err)
// 	}
// 	return &fmpb.UserPoolBalanceOfResponse{
// 		Success: true,
// 		Balance: balance,
// 	}, nil
// }

// // -=-=-=-=-=-=-=-=-=-=-=-=-=-=- MSIG -=-=-=-=-=-=-=-=-=-=-=-=-=-=-

// // func (s *FilecoinServer) MSigInspect(ctx context.Context, req *fmpb) {

// // }

// func (s *FilecoinServer) MSigMainApprove(ctx context.Context, req *fmpb.MSigMainApproveRequest) (*fmpb.MSigMainApproveResponse, error) {
// 	fmt.Println(req)
// 	liquidId64, err := strconv.ParseInt(req.LiquidId, 10, 64)
// 	txType, filAmount, userId, approve_status, msigId, err := query.GetTxDetailsFromLiquidityTxLiquidId(liquidId64)
// 	if err != nil {
// 		return &fmpb.MSigMainApproveResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to get data from liquidity tx's liquidity id", err)
// 	}

// 	fmt.Println(txType, filAmount, userId, approve_status, msigId)
// 	switch txType {
// 	case "msig_withdraw":
// 		if approve_status != "propose_accept" {
// 			return &fmpb.MSigMainApproveResponse{
// 				Success: false,
// 				Cid:     "",
// 			}, fmt.Errorf("not accepted propose")
// 		}
// 	default:
// 		return &fmpb.MSigMainApproveResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("unknown tx type")
// 	}

// 	if err != nil {
// 		return &fmpb.MSigMainApproveResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to query to get liquid id to tx id: %v", err)
// 	}

// 	message, messageCID, err := MSigMainApprove(msigId)
// 	if err != nil {
// 		return &fmpb.MSigMainApproveResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := SignMessage(os.Getenv("MAIN_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigMainApproveResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigMainApproveResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	approveStatus := "approve_pending"

// 	updateLiquidityTx := &models.LiquidityTx{
// 		LiquidID:      liquidId64,
// 		TxMessage:     &txCID,
// 		ApproveStatus: &approveStatus,
// 	}
// 	err = query.UpdateLiquidityTxDetails(updateLiquidityTx)
// 	if err != nil {
// 		fmt.Printf("fail to update msig approve withdraw liquidity tx db: %v", err)
// 	}

// 	go func() {
// 		switch txType {
// 		case "msig_withdraw":
// 			receipt, err := CheckMessageStatus(txCID)
// 			if err != nil {
// 				fmt.Printf("메시지 상태 확인 오류: %v\n", err)
// 				return
// 			}

// 			var approveReturn multisig.ApproveReturn

// 			err = approveReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
// 			if err != nil {
// 				fmt.Printf("CBOR 디코딩 오류: %v", err)
// 				return
// 			}
// 			if err != nil {
// 				fmt.Printf("반환 값 디코딩 오류: %v\n", err)
// 				return
// 			}

// 			if approveReturn.Applied == true && approveReturn.Code == 0 {
// 				userId64, err := strconv.ParseInt(userId, 10, 64) // 문자열을 32비트 정수로 변환
// 				if err != nil {
// 					fmt.Printf("fail to parse user id string to int64: %v", err)
// 				}

// 				userId := int(userId64)
// 				updateLiquidityInfo := &models.LiquidityInfo{
// 					UserID: &userId,
// 				}
// 				err = query.UpdateLiquidityInfoDetails(updateLiquidityInfo, "0", filAmount)
// 				if err != nil {
// 					fmt.Printf("fail to update msig withdraw liquidity info db: %v", err)
// 				}

// 				status := "출금완료"
// 				approveStatus := "approve_success"

// 				updateLiquidityTx := &models.LiquidityTx{
// 					LiquidID:      liquidId64,
// 					Status:        &status,
// 					TxMessage:     &txCID,
// 					ApproveStatus: &approveStatus,
// 				}
// 				err = query.UpdateLiquidityTxDetails(updateLiquidityTx)
// 				if err != nil {
// 					fmt.Printf("fail to update msig approve withdraw liquidity tx db: %v", err)
// 				}
// 			} else {
// 				approveStatus := "approve_reject:" + approveReturn.Code.String()
// 				updateLiquidityTx := &models.LiquidityTx{
// 					LiquidID:      liquidId64,
// 					ApproveStatus: &approveStatus,
// 				}
// 				err = query.UpdateLiquidityTxDetails(updateLiquidityTx)
// 				if err != nil {
// 					fmt.Printf("error to update msig approve withdraw reject liquidity tx db: %v", err)
// 				}
// 			}
// 		default:
// 			fmt.Println("approve goroutine: unknown tx type")
// 		}
// 	}()

// 	return &fmpb.MSigMainApproveResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) MSigMainCancel(ctx context.Context, req *fmpb.MSigMainCancelRequest) (*fmpb.MSigMainCancelResponse, error) {
// 	message, messageCID, err := MSigMainCancel(req.TxId)
// 	if err != nil {
// 		return &fmpb.MSigMainCancelResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := SignMessage(os.Getenv("MAIN_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigMainCancelResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigMainCancelResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigMainCancelResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) MSigProposeSend(ctx context.Context, req *fmpb.MSigProposeSendRequest) (*fmpb.MSigProposeSendResponse, error) {
// 	message, messageCID, err := MSigProposeJustSend(req.ToAddress, req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposeSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := SignMessage(os.Getenv("SUB_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigProposeSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposeSendResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigProposeSendResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) MSigProposePoolWithdraw(ctx context.Context, req *fmpb.MSigProposePoolWithdrawRequest) (*fmpb.MSigProposePoolWithdrawResponse, error) {
// 	fmt.Printf("%+v", req)
// 	amount := RemoveDotFromNumberString(req.Amount)
// 	message, messageCID, err := MSigProposePoolWithdraw(req.FromF1Address, req.ToFilAddress, amount)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolWithdrawResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := SignMessage(os.Getenv("SUB_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolWithdrawResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolWithdrawResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	// TODO stat에 넣기

// 	// liquidity tx update
// 	liquidId, err := strconv.ParseInt(req.LiquidId, 10, 64)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolWithdrawResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("fail to parse user id string to int64: %v", err)
// 	}

// 	status := "출금진행중"
// 	txType := "msig_withdraw"
// 	approveStatus := "propose_pending"

// 	updateLiquidityTx := &models.LiquidityTx{
// 		LiquidID:      liquidId,
// 		FilAmount:     &req.Amount,
// 		Status:        &status,
// 		Type:          &txType,
// 		TxMessage:     &txCID,
// 		ApproveStatus: &approveStatus,
// 	}

// 	err = query.UpdateLiquidityTxDetails(updateLiquidityTx)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolWithdrawResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to update db liquidy tx: %v", err)
// 	}

// 	go func() {
// 		receipt, err := CheckMessageStatus(txCID)
// 		if err != nil {
// 			fmt.Printf("메시지 상태 확인 오류: %v\n", err)
// 			return
// 		}

// 		var proposeReturn multisig.ProposeReturn

// 		err = proposeReturn.UnmarshalCBOR(bytes.NewReader(receipt.Return))
// 		if err != nil {
// 			fmt.Printf("CBOR 디코딩 오류: %v", err)
// 			return
// 		}
// 		if err != nil {
// 			fmt.Printf("반환 값 디코딩 오류: %v\n", err)
// 			return
// 		}

// 		if receipt.ExitCode == 0 {
// 			approveStatus := "propose_accept"
// 			txId := fmt.Sprintf("%d", uint64(proposeReturn.TxnID))
// 			updateLiquidityTx := &models.LiquidityTx{
// 				LiquidID:      liquidId,
// 				ApproveStatus: &approveStatus,
// 				MSigID:        &txId,
// 			}
// 			err = query.UpdateLiquidityTxDetails(updateLiquidityTx)
// 			if err != nil {
// 				fmt.Printf("error to update propose withdraw accept db liquidity tx: %v", err)
// 			}
// 		} else {
// 			approveStatus := "propose_reject:" + receipt.ExitCode.Error()
// 			updateLiquidityTx := &models.LiquidityTx{
// 				LiquidID:      liquidId,
// 				ApproveStatus: &approveStatus,
// 			}
// 			err = query.UpdateLiquidityTxDetails(updateLiquidityTx)
// 			if err != nil {
// 				fmt.Printf("error to update propose withdraw reject db liquidity tx: %v", err)
// 			}
// 		}
// 	}()

// 	return &fmpb.MSigProposePoolWithdrawResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) MSigProposePoolPayBorrowed(ctx context.Context, req *fmpb.MSigProposePoolPayBorrowedRequest) (*fmpb.MSigProposePoolPayBorrowedResponse, error) {
// 	message, messageCID, err := MSigProposePoolPayBorrowed(req.ToFilAddress, req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}

// 	signedMessage, err := SignMessage(os.Getenv("SUB_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}

// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposePoolPayBorrowedResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}

// 	return &fmpb.MSigProposePoolPayBorrowedResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) MSigProposeVaultBorrow(ctx context.Context, req *fmpb.MSigProposeVaultBorrowRequest) (*fmpb.MSigProposeVaultBorrowResponse, error) {
// 	message, messageCID, err := MSigProposeVaultBorrow(req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := SignMessage(os.Getenv("SUB_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultBorrowResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigProposeVaultBorrowResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) MSigProposeVaultPushFund(ctx context.Context, req *fmpb.MSigProposeVaultPushFundRequest) (*fmpb.MSigProposeVaultPushFundResponse, error) {
// 	message, messageCID, err := MSigProposeVaultPushFund(req.MinerId, req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPushFundResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := SignMessage(os.Getenv("SUB_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPushFundResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPushFundResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigProposeVaultPushFundResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }

// func (s *FilecoinServer) MSigProposeVaultPayInterest(ctx context.Context, req *fmpb.MSigProposeVaultPayInterestRequest) (*fmpb.MSigProposeVaultPayInterestResponse, error) {
// 	message, messageCID, err := MSigProposeVaultPayInterest(req.Amount)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPayInterestResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to make message: %v", err)
// 	}
// 	signedMessage, err := SignMessage(os.Getenv("SUB_AWS_KEY_ID"), message, messageCID)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPayInterestResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to sign message: %v", err)
// 	}
// 	txCID, err := MpoolPush(signedMessage)
// 	if err != nil {
// 		return &fmpb.MSigProposeVaultPayInterestResponse{
// 			Success: false,
// 			Cid:     "",
// 		}, fmt.Errorf("error to mpool push: %v", err)
// 	}
// 	return &fmpb.MSigProposeVaultPayInterestResponse{
// 		Success: true,
// 		Cid:     txCID,
// 	}, nil
// }
