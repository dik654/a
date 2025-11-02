package models

import "time"

type VaspApiRequestRecord struct {
	CreatedAt           time.Time
	RequestUri          string
	RequestOrigin       string
	RequestDatetime     string
	RequestNonce        string
	RequestPubKey       string
	RequestRemotePubKey string
	RequestSignature    string
	RequestBody         string
}
