package dto

import "encoding/json"

type Ivms struct {
	Ivms101 struct {
		Originator struct {
			OriginatorPersons []Person `json:"originatorPersons"`
			AccountNumber     []string `json:"accountNumber"`
		} `json:"Originator"`

		Beneficiary struct {
			BeneficiaryPersons []Person `json:"beneficiaryPersons"`
			AccountNumber      []string `json:"accountNumber"`
		} `json:"Beneficiary"`

		OriginatingVASP struct {
			OriginatingVASP LegalPersonHolder `json:"originatingVASP"`
		} `json:"OriginatingVASP"`

		BeneficiaryVASP struct {
			BeneficiaryVASP LegalPersonHolder `json:"beneficiaryVASP"`
		} `json:"BeneficiaryVASP"`
	} `json:"ivms101"`
}

type Person struct {
	LegalPerson   *LegalPerson   `json:"legalPerson,omitempty"`
	NaturalPerson *NaturalPerson `json:"naturalPerson,omitempty"`
}

type NaturalPerson struct {
	Name struct {
		NameIdentifier []struct {
			PrimaryIdentifier   string `json:"primaryIdentifier"`
			SecondaryIdentifier string `json:"secondaryIdentifier,omitempty"`
			NameIdentifierType  string `json:"nameIdentifierType"`
		} `json:"nameIdentifier"`
		LocalNameIdentifier []struct {
			PrimaryIdentifier   string `json:"primaryIdentifier"`
			SecondaryIdentifier string `json:"secondaryIdentifier,omitempty"`
			NameIdentifierType  string `json:"nameIdentifierType"`
		} `json:"localNameIdentifier"`
	} `json:"name"`
	DateAndPlaceOfBirth *struct {
		DateOfBirth string `json:"dateOfBirth"`
	} `json:"dateAndPlaceOfBirth,omitempty"`
}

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
	} `json:"geographicAddress"`

	NationalIdentification *NationalIdentification `json:"nationalIdentification,omitempty"`

	CountryOfRegistration string `json:"countryOfRegistration,omitempty"`
}

type LegalPersonHolder struct {
	LegalPerson LegalPerson `json:"legalPerson"`
}

type NationalIdentification struct {
	NationalIdentifier     string `json:"nationalIdentifier,omitempty"`
	NationalIdentifierType string `json:"nationalIdentifierType,omitempty"`
	RegistrationAuthority  string `json:"registrationAuthority,omitempty"`
}

// "" / null / {} 모두 허용
func (n *NationalIdentification) UnmarshalJSON(b []byte) error {
	// null이면 그대로 nil 취급되도록
	if string(b) == "null" {
		return nil
	}
	// 빈 문자열이면 빈 객체로 취급
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		// b가 문자열이었다면(예: ""), 그냥 no-op
		// 필요하면 여기서 특정 포맷 문자열 파싱 로직을 추가
		return nil
	}
	// 그 외에는 정상적인 객체라고 가정하고 파싱
	type alias NationalIdentification
	var tmp alias
	if err := json.Unmarshal(b, &tmp); err != nil {
		return err
	}
	*n = NationalIdentification(tmp)
	return nil
}

type CodeRequest struct {
	Currency             string `json:"currency"`
	TransferId           string `json:"transferId"`
	Amount               string `json:"amount"`
	TradePrice           string `json:"tradePrice"`
	TradeCurrency        string `json:"tradeCurrency"`
	IsExceedingThreshold string `json:"isExceedingThreshold"`
	Body                 struct {
		Ivms
	}
}
