package dto

type VerifyAddressPayload struct {
	Body struct {
		Ivms101 struct {
			Beneficiary struct {
				AccountNumber      []string `json:"accountNumber"`
				BeneficiaryPersons []struct {
					NaturalPerson struct {
						Name struct {
							NameIdentifier []struct {
								PrimaryIdentifier   string `json:"primaryIdentifier"`
								SecondaryIdentifier string `json:"secondaryIdentifier"`
								NameIdentifierType  string `json:"nameIdentifierType"`
							} `json:"nameIdentifier"`
							LocalNameIdentifier []struct {
								PrimaryIdentifier   string `json:"primaryIdentifier"`
								SecondaryIdentifier string `json:"secondaryIdentifier"`
								NameIdentifierType  string `json:"nameIdentifierType"`
							} `json:"localNameIdentifier"`
						} `json:"name"`
					} `json:"naturalPerson"`
				} `json:"beneficiaryPersons"`
			} `json:"Beneficiary"`
		} `json:"ivms101"`
	} `json:"body"`
}
