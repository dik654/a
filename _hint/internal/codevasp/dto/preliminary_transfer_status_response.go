package dto

type PreliminaryTransferStatusResponse struct {
	TransferID string `json:"transferId"`
	Status     string `json:"status"`
	TxID       string `json:"txid"`
	Vout       string `json:"vout"`
}
