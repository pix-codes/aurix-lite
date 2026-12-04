package domain

import "time"

type TransferStatus string

const (
	TransferPending   TransferStatus = "pending"
	TransferCompleted TransferStatus = "completed"
	TransferFailed    TransferStatus = "failed"
)

type ReviewStatus string

const (
	ReviewNone     ReviewStatus = "none"
	ReviewFlagged  ReviewStatus = "flagged"
	ReviewApproved ReviewStatus = "approved"
)

type Transfer struct {
	ID                   string
	IdempotencyKey       string
	RequestFingerprint   string
	SourceAccountID      int64
	DestinationAccountID int64
	SourceUserID         int64
	DestinationUserID    int64
	BeneficiaryName      string
	Amount               Money
	ReferenceNumber      string
	Status               TransferStatus
	ReviewStatus         ReviewStatus
	ReviewedBy           *int64
	ReviewedAt           *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
