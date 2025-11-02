package dto

type VerifyAddressResponse struct {
	Result                  string `json:"result"`
	ReasonType              string `json:"reasonType"`
	ReasonMsg               string `json:"reasonMsg"`
	BeneficiaryVaspEntityId string `json:"beneficiaryVaspEntityId"`
}
