package dto

type GetVaspListResponse struct {
	Vasps []Vasp `json:"vasps"`
}

type PubKey struct {
	PubKey    string `json:"pubkey"`
	ExpiresAt string `json:"expiresAt"`
}

type Vasp struct {
	VaspName              string   `json:"vaspName"`
	VaspLegalName         string   `json:"vaspLegalName"`
	Health                string   `json:"health"`
	VaspEntityId          string   `json:"vaspEntityId"`
	CountryOfRegistration string   `json:"countryOfRegistration"`
	AllianceName          string   `json:"allianceName"`
	PubKeys               []PubKey `json:"pubkeys"`
}
