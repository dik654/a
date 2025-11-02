package models

type ExtendedSyncerTask struct {
	SyncerTask

	ReceiptBlock      *uint64 `json:"receipt_block,omitempty" db:"receipt_block"`
	ConfirmationBlock *uint64 `json:"confirmation_block,omitempty" db:"confirmation_block"`
}
