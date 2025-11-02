package handler

import (
	"context"
	ethpb "fm-go-rpc/pkg/ethereum"
)

func (s *EthereumServer) PostMSigApprove(ctx context.Context, req *ethpb.PostMSigApproveRequest) (*ethpb.PostMSigApproveResponse, error) {
	// tx, err := hot_msig_blockchain.MSigApprove("6")
	// if err != nil {
	// 	return &ethpb.PostMSigApproveResponse{}, errs.MapToGRPCError(err)
	// }

	// accessKey := internaltypes.MAIN_AWS_ACCESS_KEY
	// secretKey := internaltypes.MAIN_AWS_SECRET_ACCESS_KEY
	// kmsSession := awskms.GetAwsSession(accessKey, secretKey)
	// kmsClient := kms.New(kmsSession)
	// signedTx, err := awskms.AwsKmsSignEthereum(kmsClient, "f060eeba-c9ee-44ba-bd95-264bf7404894", tx, big.NewInt(11155111))
	// if err != nil {
	// 	return &ethpb.PostMSigApproveResponse{}, errs.MapToGRPCError(err)
	// }
	// tx, err = blockchain.SendTx(signedTx)
	// if err != nil {
	// 	return &ethpb.PostMSigApproveResponse{}, errs.MapToGRPCError(err)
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
	return &ethpb.PostMSigApproveResponse{}, nil
}
