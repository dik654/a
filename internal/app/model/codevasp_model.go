package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// VaspApiRequest는 CodeVASP API 요청 로그를 나타냅니다.
type VaspApiRequest struct {
	ID                  int64     `db:"id"`
	CreatedAt           time.Time `db:"created_at"`
	UpdatedAt           time.Time `db:"updated_at"`
	RequestOrigin       string    `db:"request_origin"`
	RequestDatetime     string    `db:"request_datetime"`
	RequestNonce        string    `db:"request_nonce"`
	RequestPubKey       string    `db:"request_pubkey"`
	RequestRemotePubKey string    `db:"request_remote_pubkey"`
	RequestSignature    string    `db:"request_signature"`
	RequestBody         string    `db:"request_body"`
	RequestURI          string    `db:"request_uri"`
}

// VaspApiResponse는 CodeVASP API 응답 로그를 나타냅니다.
type VaspApiResponse struct {
	ID                  int64     `db:"id"`
	CreatedAt           time.Time `db:"created_at"`
	UpdatedAt           time.Time `db:"updated_at"`
	RequestOrigin       string    `db:"request_origin"`
	RequestDatetime     time.Time `db:"request_datetime"`
	RequestNonce        string    `db:"request_nonce"`
	RequestPubKey       string    `db:"request_pubkey"`
	RequestRemotePubKey string    `db:"request_remote_pubkey"`
	RequestSignature    string    `db:"request_signature"`
	ResponseBody        string    `db:"response_body"`
}

// VaspDepositRecord는 CodeVASP를 통한 입금 기록을 나타냅니다.
type VaspDepositRecord struct {
	ID                 int64           `db:"id"`
	CreatedAt          time.Time       `db:"created_at"`
	UpdatedAt          time.Time       `db:"updated_at"`
	TransferID         string          `db:"transfer_id"`
	OriginatingVASP    string          `db:"originating_vasp"`
	Network            string          `db:"network"`
	Currency           string          `db:"currency"`
	FromAddress        string          `db:"from_address"`
	ToAddress          string          `db:"to_address"`
	Amount             decimal.Decimal `db:"amount"`
	TradeCurrency      string          `db:"trade_currency"`
	TradePrice         decimal.Decimal `db:"trade_price"`
	VerificationStatus string          `db:"verification_status"`
	TransferStatus     string          `db:"transfer_status"`
	TxID               string          `db:"tx_id"`
	Vout               string          `db:"vout"`
	ReasonType         string          `db:"reason_type"`
	ReasonMessage      string          `db:"reason_message"`
}

// VaspWithdrawRecord는 CodeVASP를 통한 출금 기록을 나타냅니다.
type VaspWithdrawRecord struct {
	ID                 int64           `db:"id"`
	CreatedAt          time.Time       `db:"created_at"`
	UpdatedAt          time.Time       `db:"updated_at"`
	TransferID         string          `db:"transfer_id"`
	BeneficiaryVASP    string          `db:"beneficiary_vasp"`
	Network            string          `db:"network"`
	Currency           string          `db:"currency"`
	FromAddress        string          `db:"from_address"`
	ToAddress          string          `db:"to_address"`
	Amount             decimal.Decimal `db:"amount"`
	TradeCurrency      string          `db:"trade_currency"`
	TradePrice         decimal.Decimal `db:"trade_price"`
	VerificationStatus string          `db:"verification_status"`
	TransferStatus     string          `db:"transfer_status"`
	TxID               string          `db:"tx_id"`
	Vout               string          `db:"vout"`
	ReasonType         string          `db:"reason_type"`
	ReasonMessage      string          `db:"reason_message"`
}

// IVMS101Payload는 복호화된 IVMS101 페이로드를 나타냅니다.
type IVMS101Payload struct {
	IVMS101 IVMS101Data `json:"ivms101"`
}

// VerifyAddressPayload는 주소 검증 요청의 복호화된 페이로드를 나타냅니다.
// 실제 payload 구조: {"ivms101": {"Beneficiary": {...}}}
type VerifyAddressPayload struct {
	Ivms101 struct {
		Beneficiary OriginatorBeneficiary `json:"Beneficiary"`
	} `json:"ivms101"`
}

// CodeRequest는 CodeVASP 요청의 복호화된 페이로드를 나타냅니다.
// 실제 payload 구조: {"ivms101": {...}}
type CodeRequest struct {
	Ivms101 IVMS101Full `json:"ivms101"`
}

// IVMS101Full은 전체 IVMS101 데이터를 나타냅니다.
type IVMS101Full struct {
	Originator       OriginatorData        `json:"Originator"`
	Beneficiary      BeneficiaryData       `json:"Beneficiary"`
	OriginatingVASP  OriginatingVASPHolder `json:"OriginatingVASP,omitempty"`
	BeneficiaryVASP  BeneficiaryVASPHolder `json:"BeneficiaryVASP,omitempty"`
}

// OriginatingVASPHolder는 OriginatingVASP를 감싸는 구조체입니다.
type OriginatingVASPHolder struct {
	OriginatingVASP LegalPersonHolder `json:"originatingVASP"`
}

// BeneficiaryVASPHolder는 BeneficiaryVASP를 감싸는 구조체입니다.
type BeneficiaryVASPHolder struct {
	BeneficiaryVASP LegalPersonHolder `json:"beneficiaryVASP"`
}

// LegalPersonHolder는 법인 정보를 감싸는 구조체입니다.
type LegalPersonHolder struct {
	LegalPerson LegalPersonDetail `json:"legalPerson"`
}

// LegalPersonDetail은 상세 법인 정보를 나타냅니다.
type LegalPersonDetail struct {
	Name struct {
		NameIdentifier []struct {
			LegalPersonName               string `json:"legalPersonName"`
			LegalPersonNameIdentifierType string `json:"legalPersonNameIdentifierType"`
		} `json:"nameIdentifier"`
	} `json:"name"`
	GeographicAddress []struct {
		AddressType string   `json:"addressType"`
		TownName    string   `json:"townName"`
		AddressLine []string `json:"addressLine"`
		Country     string   `json:"country"`
	} `json:"geographicAddress"`
	NationalIdentification *struct {
		NationalIdentifier     string `json:"nationalIdentifier"`
		NationalIdentifierType string `json:"nationalIdentifierType"`
		RegistrationAuthority  string `json:"registrationAuthority"`
	} `json:"nationalIdentification,omitempty"`
	CountryOfRegistration string `json:"countryOfRegistration"`
}

// ErrorResponse는 에러 응답을 나타냅니다.
type ErrorResponse struct {
	ErrorType string `json:"errorType"`
	ErrorMsg  string `json:"errorMsg"`
}

// IVMS101Data는 IVMS101 표준 데이터를 나타냅니다.
type IVMS101Data struct {
	Originator  *OriginatorBeneficiary `json:"Originator,omitempty"`
	Beneficiary *OriginatorBeneficiary `json:"Beneficiary,omitempty"`
}

// OriginatorData는 송신자 정보를 나타냅니다.
type OriginatorData struct {
	OriginatorPersons []Person `json:"originatorPersons"`
	AccountNumber     []string `json:"accountNumber"`
}

// BeneficiaryData는 수신자 정보를 나타냅니다.
type BeneficiaryData struct {
	BeneficiaryPersons []Person `json:"beneficiaryPersons"`
	AccountNumber      []string `json:"accountNumber"`
}

// OriginatorBeneficiary는 송신자 또는 수신자 정보를 나타냅니다. (레거시 - VerifyAddress에서 사용)
type OriginatorBeneficiary struct {
	OriginatorPersons    []Person `json:"originatorPersons"`
	BeneficiaryPersons   []Person `json:"beneficiaryPersons"`
	AccountNumber        []string `json:"accountNumber"`
	PrimaryIdentifier    string   `json:"primaryIdentifier,omitempty"`
	SecondaryIdentifier  string   `json:"secondaryIdentifier,omitempty"`
	DateAndPlaceOfBirth  *Birth   `json:"dateAndPlaceOfBirth,omitempty"`
	GeographicAddress    *Address `json:"geographicAddress,omitempty"`
	NationalIdentification *NationalID `json:"nationalIdentification,omitempty"`
}

// Person는 사람 정보를 나타냅니다.
type Person struct {
	NaturalPerson *NaturalPerson `json:"naturalPerson,omitempty"`
	LegalPerson   *LegalPerson   `json:"legalPerson,omitempty"`
}

// NaturalPerson는 자연인 정보를 나타냅니다.
type NaturalPerson struct {
	Name                   *Name       `json:"name,omitempty"`
	GeographicAddress      *Address    `json:"geographicAddress,omitempty"`
	NationalIdentification *NationalID `json:"nationalIdentification,omitempty"`
	DateAndPlaceOfBirth    *Birth      `json:"dateAndPlaceOfBirth,omitempty"`
}

// LegalPerson는 법인 정보를 나타냅니다.
type LegalPerson struct {
	Name struct {
		NameIdentifier []struct {
			LegalPersonName               string `json:"legalPersonName"`
			LegalPersonNameIdentifierType string `json:"legalPersonNameIdentifierType"`
		} `json:"nameIdentifier"`
	} `json:"name"`
	GeographicAddress []struct {
		AddressType string   `json:"addressType"`
		TownName    string   `json:"townName"`
		AddressLine []string `json:"addressLine"`
		Country     string   `json:"country"`
	} `json:"geographicAddress,omitempty"`
	NationalIdentification *struct {
		NationalIdentifier     string `json:"nationalIdentifier,omitempty"`
		NationalIdentifierType string `json:"nationalIdentifierType,omitempty"`
		RegistrationAuthority  string `json:"registrationAuthority,omitempty"`
	} `json:"nationalIdentification,omitempty"`
	CountryOfRegistration string `json:"countryOfRegistration,omitempty"`
}

// Name은 이름 정보를 나타냅니다.
type Name struct {
	NameIdentifier      []NameIdentifier `json:"nameIdentifier"`
	LocalNameIdentifier []NameIdentifier `json:"localNameIdentifier,omitempty"`
}

// NameIdentifier는 이름 식별자를 나타냅니다.
type NameIdentifier struct {
	PrimaryIdentifier   string `json:"primaryIdentifier"`
	SecondaryIdentifier string `json:"secondaryIdentifier"`
	NameIdentifierType  string `json:"nameIdentifierType"`
}

// Address는 주소 정보를 나타냅니다.
type Address struct {
	AddressType      string   `json:"addressType,omitempty"`
	Department       string   `json:"department,omitempty"`
	SubDepartment    string   `json:"subDepartment,omitempty"`
	StreetName       string   `json:"streetName,omitempty"`
	BuildingNumber   string   `json:"buildingNumber,omitempty"`
	BuildingName     string   `json:"buildingName,omitempty"`
	Floor            string   `json:"floor,omitempty"`
	PostBox          string   `json:"postBox,omitempty"`
	Room             string   `json:"room,omitempty"`
	PostCode         string   `json:"postCode,omitempty"`
	TownName         string   `json:"townName,omitempty"`
	TownLocationName string   `json:"townLocationName,omitempty"`
	DistrictName     string   `json:"districtName,omitempty"`
	CountrySubDivision string `json:"countrySubDivision,omitempty"`
	AddressLine      []string `json:"addressLine"`
	Country          string   `json:"country,omitempty"`
}

// Birth는 생년월일과 출생지 정보를 나타냅니다.
type Birth struct {
	DateOfBirth  string `json:"dateOfBirth,omitempty"`
	PlaceOfBirth string `json:"placeOfBirth,omitempty"`
}

// NationalID는 국가 식별 정보를 나타냅니다.
type NationalID struct {
	NationalIdentifier     string `json:"nationalIdentifier,omitempty"`
	NationalIdentifierType string `json:"nationalIdentifierType,omitempty"`
	CountryOfIssue         string `json:"countryOfIssue,omitempty"`
	RegistrationAuthority  string `json:"registrationAuthority,omitempty"`
}
