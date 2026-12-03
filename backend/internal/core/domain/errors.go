package domain

import "errors"

var (
	ErrInvalidAmount      = errors.New("domain: invalid amount")
	ErrInsufficientFunds  = errors.New("domain: insufficient funds")
	ErrSelfTransfer       = errors.New("domain: self-transfer not allowed")
	ErrBeneficiaryMissing = errors.New("domain: beneficiary not found")
	ErrUserNotFound       = errors.New("domain: user not found")
	ErrForbidden          = errors.New("domain: forbidden")
)
