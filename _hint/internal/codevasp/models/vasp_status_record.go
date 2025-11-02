package models

import "time"

type VaspStatusRecord struct {
	CreatedAt      time.Time
	TransferType   string // "withdraw" 또는 "deposit"
	TransferID     string
	PreviousStatus string
	NewStatus      string
}
