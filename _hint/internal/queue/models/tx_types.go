package models

type TxType uint8

const (
	LpPoolDeposit TxType = iota
	BpPoolPayInterest
	BpPoolPayBorrowed
	LpPoolProposeWithdraw
	LpPoolApproveWithdraw
	LpPoolRejectWithdraw
	BpPoolProposeBorrow
	BpPoolApproveBorrow
	BpPoolRejectBorrow
	PoolProposeCompanyTransfer
	PoolapproveCompanyTransfer
)
