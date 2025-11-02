package handler

import (
	"context"
	ethpb "fm-go-rpc/pkg/ethereum"
)

func (s *EthereumServer) PostUserJustSend(ctx context.Context, req *ethpb.PostUserJustSendRequest) (*ethpb.PostUserJustSendResponse, error) {
	// tx, err := general_blockchain.UserJustSend("0x902a6b0A1F5Abf6AfB81B03DD4914cd2AdB39A12", "0x902a6b0A1F5Abf6AfB81B03DD4914cd2AdB39A12", "1")
	// if err != nil {
	// 	return &ethpb.PostUserJustSendResponse{}, errs.MapToGRPCError(err)
	// }

	// accessKey := internaltypes.SUB_AWS_ACCESS_KEY
	// secretKey := internaltypes.SUB_AWS_SECRET_ACCESS_KEY
	// kmsSession := awskms.GetAwsSession(accessKey, secretKey)
	// kmsClient := kms.New(kmsSession)
	// signedTx, err := awskms.AwsKmsSignEthereum(kmsClient, "1e2804c6-146d-4ca3-b349-97ce4c1ccd3e", tx, big.NewInt(11155111))
	// if err != nil {
	// 	return &ethpb.PostUserJustSendResponse{}, errs.MapToGRPCError(err)
	// }
	// tx, err = blockchain.SendTx(signedTx)
	// if err != nil {
	// 	return &ethpb.PostUserJustSendResponse{}, errs.MapToGRPCError(err)
	// }
	return &ethpb.PostUserJustSendResponse{}, nil
}
