package domain

import "time"

type Beneficiary struct {
	ID            int64
	OwnerUserID   int64
	Name          string
	AccountNumber string
	CreatedAt     time.Time
	DeletedAt     *time.Time
}
