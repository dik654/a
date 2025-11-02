package dto

type PreliminaryTransferResponse struct {
	Result          string `json:"result"`
	ReasonType      string `json:"reasonType"`
	ReasonMsg       string `json:"reasonMsg"`
	TransferID      string `json:"transferId"`
	BeneficiaryVasp any    `json:"beneficiaryVasp"` // 필요 시 구조체로 정의
	Payload         string `json:"payload"`
}
