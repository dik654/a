package handler

import (
	"context"
	ethpb "fm-go-rpc/pkg/ethereum"
)

func (s *EthereumServer) PostMSigProposeJustSend(ctx context.Context, req *ethpb.PostMSigProposeJustSendRequest) (*ethpb.PostMSigProposeJustSendResponse, error) {
	// tx, err := hot_msig_blockchain.MsigProposeJustSend("0x902a6b0A1F5Abf6AfB81B03DD4914cd2AdB39A12", "1")
	// if err != nil {
	// 	return &ethpb.PostMSigProposeJustSendResponse{}, errs.MapToGRPCError(err)
	// }

	// accessKey := internaltypes.SUB_AWS_ACCESS_KEY
	// secretKey := internaltypes.SUB_AWS_SECRET_ACCESS_KEY
	// kmsSession := awskms.GetAwsSession(accessKey, secretKey)
	// kmsClient := kms.New(kmsSession)
	// signedTx, err := awskms.AwsKmsSignEthereum(kmsClient, "1e2804c6-146d-4ca3-b349-97ce4c1ccd3e", tx, big.NewInt(11155111))
	// if err != nil {
	// 	return &ethpb.PostMSigProposeJustSendResponse{}, errs.MapToGRPCError(err)
	// }
	// tx, err = blockchain.SendTx(signedTx)
	// if err != nil {
	// 	return &ethpb.PostMSigProposeJustSendResponse{}, errs.MapToGRPCError(err)
	// }
	// fmt.Printf("%+v", tx)
	// receipt, err := view.WaitForTransactionAndGetReceipt(tx)
	// if err != nil {
	// 	return nil, errs.MapToGRPCError(err)
	// }
	// fmt.Printf("%+v", receipt)
	// txId, err := view.GetTxIndexFromSubmitEvent(receipt)
	// if err != nil {
	// 	return nil, errs.MapToGRPCError(err)
	// }
	// fmt.Println(txId)
	return &ethpb.PostMSigProposeJustSendResponse{}, nil
}
