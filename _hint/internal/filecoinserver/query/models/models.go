package models

import "time"

type TotalLiquidityInfo struct {
	TotalLiquidityInfoID       *uint64 `json:"total_liquidity_info_id" db:"total_liquidity_info_id"`             // bigint(20), auto_increment
	TotalHot                   *string `json:"total_hot" db:"total_hot"`                                         // decimal(36,18), NULL 가능
	TotalCold                  *string `json:"total_cold" db:"total_cold"`                                       // decimal(36,18), NULL 가능
	TotalBorrowed              *string `json:"total_borrowed" db:"total_borrowed"`                               // decimal(36,18), NULL 가능
	TotalZfil                  *string `json:"total_zfil" db:"total_zfil"`                                       // decimal(36,18), NULL 가능
	CompanyMiddleWalletBalance *string `json:"company_middle_wallet_balance" db:"company_middle_wallet_balance"` // decimal(36,18), NULL 가능
	LiquidityAPY               *string `json:"liquidity_apy" db:"liquidity_apy"`                                 // decimal(3,3), NULL 가능
	BorrowAPY                  *string `json:"borrow_apy" db:"borrow_apy"`                                       // decimal(3,3), NULL 가능
}

type Wallet struct {
	WalletID    *uint64    `json:"wallet_id" db:"wallet_id"`         // bigint, auto_increment
	UserID      *uint64    `json:"user_id" db:"user_id"`             // int, NULL 가능
	Status      *string    `json:"status" db:"status"`               // varchar(100), NULL 가능
	RegDate     *time.Time `json:"reg_date" db:"reg_date"`           // datetime, NULL 가능
	LpKeyID     *string    `json:"lp_key_id" db:"lp_key_id"`         // varchar(100), NULL 가능
	LpF1Address *string    `json:"lp_f1_address" db:"lp_f1_address"` // varchar(100), NULL 가능
	BpKeyID     *string    `json:"bp_key_id" db:"bp_key_id"`         // varchar(100), NULL 가능
	BpF1Address *string    `json:"bp_f1_address" db:"bp_f1_address"` // varchar(100), NULL 가능
}

type LiquidityTxStat struct {
	StatID     uint64  `json:"stat_id" db:"stat_id"`         // bigint, auto_increment
	LiquidID   uint64  `json:"liquid_id" db:"liquid_id"`     // bigint, NOT NULL
	CID        *string `json:"cid" db:"cid"`                 // varchar(100), NULL 가능
	Status     *string `json:"status" db:"status"`           // varchar(100), NULL 가능
	ExitCode   *int    `json:"exit_code" db:"exit_code"`     // int, NULL 가능
	ReturnData *string `json:"return_data" db:"return_data"` // varchar(100), NULL 가능
	Memo       *string `json:"memo" db:"memo"`               // varchar(100), NULL 가능
}

type LiquidityInfo struct {
	LqInfoID           uint64  `json:"lq_info_id" db:"lq_info_id"`             // bigint, auto_increment
	UserID             *uint64 `json:"user_id" db:"user_id"`                   // int, NULL 가능
	WalletID           *uint64 `json:"wallet_id" db:"wallet_id"`               // bigint, NULL 가능
	LiquidityAmount    *string `json:"liquidity_amount" db:"liquidity_amount"` // decimal(36,18), NULL 가능
	WithdrawAmount     *string `json:"withdraw_amount" db:"withdraw_amount"`   // decimal(36,18), NULL 가능
	LpUserTotalZfil    *string `json:"lp_user_total_zfil" db:"lp_user_total_zfil"`
	LpUserTotalRewards *string `json:"lp_user_total_rewards" db:"lp_user_total_rewards"`
	EnableFil          *string `json:"enable_fil" db:"enable_fil"` // decimal(36,18), NULL 가능
	LockedFil          *string `json:"locked_fil" db:"locked_fil"` // decimal(36,18), NULL 가능
}

type LiquidityTx struct {
	LiquidID       uint64     `json:"liquid_id" db:"liquid_id"`   // bigint, auto_increment
	FilAmount      *string    `json:"fil_amount" db:"fil_amount"` // decimal(36,18), NULL 가능
	ZfilAmount     *string    `json:"zfil_amount" db:"zfil_amount"`
	UserID         *uint      `json:"user_id" db:"user_id"`                 // int, NULL 가능
	Status         *string    `json:"status" db:"status"`                   // varchar(100), NULL 가능
	WalletID       *int64     `json:"wallet_id" db:"wallet_id"`             // bigint, NULL 가능
	Type           *string    `json:"type" db:"type"`                       // varchar(100), NULL 가능
	RegDate        *time.Time `json:"reg_date" db:"reg_date"`               // datetime, NULL 가능
	OutsideAddress *string    `json:"outside_address" db:"outside_address"` // varchar(100), NULL 가능
	DepositPrice   *int64     `json:"deposit_price" db:"deposit_price"`     // bigint, NULL 가능
	TxMessage      *string    `json:"tx_message" db:"tx_message"`           // varchar(100), NULL 가능
	ApproveStatus  *string    `json:"approve_status" db:"approve_status"`   // varchar(100), NULL 가능
	MSigID         *string    `json:"msig_id" db:"msig_id"`
	LockedStatus   *string    `json:"locked_status" db:"locked_status"`
}

type LiquidityReward struct {
	LqRewardID   uint64     `json:"lq_reward_id" db:"lq_reward_id"`   // bigint, auto_increment
	RewardAmount *string    `json:"reward_amount" db:"reward_amount"` // decimal(36,18), NULL 가능
	UserID       *int       `json:"user_id" db:"user_id"`             // int, NULL 가능
	Memo         *string    `json:"memo" db:"memo"`                   // varchar(100), NULL 가능
	WalletID     *int64     `json:"wallet_id" db:"wallet_id"`         // bigint, NULL 가능
	RegDate      *time.Time `json:"reg_date" db:"reg_date"`           // datetime, NULL 가능
}

type BorrowInfo struct {
	BorrowInfoID         uint64     `json:"borrow_info_id" db:"borrow_info_id"`                 // bigint, auto_increment
	TotalBorrowAmount    *string    `json:"total_borrow_amount" db:"total_borrow_amount"`       // decimal(36,18), NULL 가능
	TotalRepaymentAmount *string    `json:"total_repayment_amount" db:"total_repayment_amount"` // decimal(36,18), NULL 가능
	UserID               *uint64    `json:"user_id" db:"user_id"`                               // bigint, NULL 가능
	WalletID             *int64     `json:"wallet_id" db:"wallet_id"`                           // bigint, NULL 가능
	RegDate              *time.Time `json:"reg_date" db:"reg_date"`                             // datetime, NULL 가능
	BPTotalFeeAmount     *string    `json:"bp_total_fee_amount" db:"bp_total_fee_amount"`       // decimal(36,18), NULL 가능
	BPTotalFeeRepaid     *string    `json:"bp_total_fee_repaid" db:"bp_total_fee_repaid"`       // decimal(36,18), NULL 가능
	WeeklyInterestCheck  *string    `json:"weekly_interest_check" db:"weekly_interest_check"`   // varchar(100), NULL 가능
}

type BorrowTx struct {
	BorrowID       uint64     `json:"borrow_id" db:"borrow_id"`             // bigint, auto_increment
	BorrowAmount   *string    `json:"borrow_amount" db:"borrow_amount"`     // decimal(36,18), NULL 가능
	UserID         *uint64    `json:"user_id" db:"user_id"`                 // bigint, NULL 가능
	RegDate        *time.Time `json:"reg_date" db:"reg_date"`               // datetime, NULL 가능
	BorrowStatus   *string    `json:"borrow_status" db:"borrow_status"`     // varchar(100), NULL 가능
	Type           *string    `json:"type" db:"type"`                       // varchar(100), NULL 가능
	TxMessage      *string    `json:"tx_message" db:"tx_message"`           // varchar(100), NULL 가능
	WalletID       *int64     `json:"wallet_id" db:"wallet_id"`             // bigint, NULL 가능
	ApproveStatus  *string    `json:"approve_status" db:"approve_status"`   // varchar(100), NULL 가능
	OutsideAddress *string    `json:"outside_address" db:"outside_address"` // varchar(100), NULL 가능
	MSigID         *string    `json:"msig_id" db:"msig_id"`
}

type RepaymentTx struct {
	RepaymentTxID   uint64     `json:"repayment_tx_id" db:"repayment_tx_id"`   // bigint, auto_increment
	UserID          *uint64    `json:"user_id" db:"user_id"`                   // int, NULL 가능
	WalletID        *uint64    `json:"wallet_id" db:"wallet_id"`               // int, NULL 가능
	RepaymentAmount *string    `json:"repayment_amount" db:"repayment_amount"` // decimal(36,18), NULL 가능
	RegDate         *time.Time `json:"reg_date" db:"reg_date"`                 // datetime, NULL 가능
	Memo            *string    `json:"memo" db:"memo"`                         // varchar(100), NULL 가능
	TxMessage       *string    `json:"tx_message" db:"tx_message"`             // varchar(100), NULL 가능
	RepaymentStatus *string    `json:"repayment_status" db:"repayment_status"` // varchar(100), NULL 가능
	RepaymentType   *string    `json:"repayment_type" db:"repayment_type"`     // varchar(100), NULL 가능
	OutsideAddress  *string    `json:"outside_address" db:"outside_address"`   // varchar(100), NULL 가능
}

type LqReward struct {
	LqRewardID   uint64     `json:"lq_reward_id" db:"lq_reward_id"`   // bigint, auto_increment
	RewardAmount *string    `json:"reward_amount" db:"reward_amount"` // decimal(36,18), NULL 가능
	UserID       *uint64    `json:"user_id" db:"user_id"`             // int, NULL 가능
	Memo         *string    `json:"memo" db:"memo"`                   // varchar(100), NULL 가능
	WalletID     *uint64    `json:"wallet_id" db:"wallet_id"`         // bigint, NULL 가능
	RegDate      *time.Time `json:"reg_date" db:"reg_date"`           // datetime, NULL 가능
}
