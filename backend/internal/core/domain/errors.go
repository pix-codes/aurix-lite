package domain

import "errors"

var (
	ErrInvalidAmount           = errors.New("domain: invalid amount")
	ErrInsufficientFunds       = errors.New("domain: insufficient funds")
	ErrSelfTransfer            = errors.New("domain: self-transfer not allowed")
	ErrBeneficiaryMissing      = errors.New("domain: beneficiary not found")
	ErrUserNotFound            = errors.New("domain: user not found")
	ErrAccountNotFound         = errors.New("domain: account not found")
	ErrDuplicateBeneficiary    = errors.New("domain: beneficiary already exists")
	ErrInvalidInput            = errors.New("domain: invalid input")
	ErrIdempotencyConflict     = errors.New("domain: idempotency key reused with a different request")
	ErrTransactionConflict     = errors.New("domain: transaction conflict")
	ErrCurrencyMismatch        = errors.New("domain: currency mismatch")
	ErrBalanceOverflow         = errors.New("domain: balance overflow")
	ErrTransferNotFound        = errors.New("domain: transfer not found")
	ErrInvalidReviewTransition = errors.New("domain: invalid review transition")
	ErrSearchUnavailable       = errors.New("domain: transaction search unavailable")
	ErrForbidden               = errors.New("domain: forbidden")
)
