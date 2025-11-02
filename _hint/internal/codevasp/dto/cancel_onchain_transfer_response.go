package dto

type CancelOnchainTransferResponse struct {
	TransferID string `json:"transferId"`
	Result     string `json:"result"`
	ReasonType string `json:"reasonType"`
}
