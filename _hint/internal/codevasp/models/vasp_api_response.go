package models

import "time"

type VaspApiResponseRecord struct {
	CreatedAt           time.Time
	UpdatedAt           time.Time
	RequestOrigin       string
	RequestDatetime     time.Time
	RequestNonce        string
	RequestPubKey       string
	RequestRemotePubKey string
	RequestSignature    string
	RequestBody         string
}
