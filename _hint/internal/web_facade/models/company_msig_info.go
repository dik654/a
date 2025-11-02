package models

type CompanyMsigInfo struct {
	ID                  int64
	Network             string
	ChainId             int64
	HotMsigAddress      string
	ColdMsigAddress     string
	ProposeAdminAddress string
	ApproveAdminAddress string
}
