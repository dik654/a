package dto

type OnchainTransferResponse struct {
	TransferID string `json:"transferId"`
	Result     string `json:"result"`
	ReasonType string `json:"reasonType"`
}
