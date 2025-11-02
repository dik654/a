package dto

// 평평 리스트용 (IVMS 아님!)
type LegalPersonFlat struct {
	FirstName      string `json:"firstName"`
	LastName       string `json:"lastName"`
	LocalFirstName string `json:"localFirstName"`
	LocalLastName  string `json:"localLastName"`
}

type PreliminaryTransferRequest struct {
	// 기본 정보
	BeneficiaryEntityId  string
	RemotePublicKey      string
	TransferId           string
	Currency             string
	Amount               string
	TokenPriceAtTime     string
	TradePrice           string
	IsExceedingThreshold bool

	// Originator (평평 필드)
	OriginatorFirstName                   string
	OriginatorLastName                    string
	OriginatorLocalFirstName              string
	OriginatorLocalLastName               string
	OriginatorLegalName                   string
	OriginatorLegalLocalName              string
	OriginatorLegalAddressType            string
	OriginatorLegalTownName               string
	OriginatorLegalAddress                []string
	OriginatorLegalCountry                string
	OriginatorLegalNationalIdentifier     string
	OriginatorLegalNationalIdentifierType string
	OriginatorLegalRegistrationAuthority  string
	OriginatorLegalCountryOfRegistration  string
	OriginatorDob                         string
	OriginatorPob                         string
	OriginatorWalletAddress               string
	OriginatorWalletAddressTag            string

	// ✅ 스펙용 평평 리스트 추가
	OriginatorLegalPersonList  []LegalPersonFlat
	BeneficiaryLegalPersonList []LegalPersonFlat

	// Beneficiary (평평 필드)
	BeneficiaryWalletAddress      string
	BeneficiaryWalletAddressTag   string
	BeneficiaryNameIdentifierType string
	BeneficiaryFirstName          string
	BeneficiaryLastName           string
	BeneficiaryLocalFirstName     string
	BeneficiaryLocalLastName      string
	BeneficiaryDob                string
	BeneficiaryPob                string
	BeneficiaryLegalName          string
	BeneficiaryLegalLocalName     string

	// ⛔️ IVMS 전용 구조 – 요청 빌드에는 쓰지 말 것
	// OriginatorPersons []Person  // 제거하거나, 쓰지 않도록 유지
}
