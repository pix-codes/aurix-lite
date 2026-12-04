package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type Event struct {
	ID      string
	Type    string
	Payload []byte
}

type EventRepository interface {
	Record(ctx context.Context, event Event) (bool, error)
}

type TransferIndexer interface {
	IndexTransfer(ctx context.Context, transfer domain.Transfer) error
	UpdateReview(ctx context.Context, transferID string, status domain.ReviewStatus, reviewedBy int64, reviewedAt time.Time) error
}

type Processor struct {
	events  EventRepository
	indexer TransferIndexer
}

type reviewPayload struct {
	TransferID   string              `json:"transfer_id"`
	ReviewStatus domain.ReviewStatus `json:"review_status"`
	ReviewedBy   int64               `json:"reviewed_by"`
	ReviewedAt   time.Time           `json:"reviewed_at"`
}

type completedPayload struct {
	TransferID           string    `json:"transfer_id"`
	SourceAccountID      int64     `json:"source_account_id"`
	DestinationAccountID int64     `json:"destination_account_id"`
	BeneficiaryName      string    `json:"beneficiary_name"`
	AmountMinor          int64     `json:"amount_minor"`
	Currency             string    `json:"currency"`
	ReferenceNumber      string    `json:"reference_number"`
	CreatedAt            time.Time `json:"created_at"`
}

func NewProcessor(events EventRepository, indexer TransferIndexer) *Processor {
	return &Processor{events: events, indexer: indexer}
}

func (p *Processor) Process(ctx context.Context, event Event) error {
	if _, err := p.events.Record(ctx, event); err != nil {
		return fmt.Errorf("audit: process event %s: %w", event.ID, err)
	}
	switch event.Type {
	case "transfer.completed.v1":
		var payload completedPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return fmt.Errorf("audit: decode transfer payload: %w", err)
		}
		transfer := domain.Transfer{
			ID:                   payload.TransferID,
			BeneficiaryName:      payload.BeneficiaryName,
			Amount:               domain.Money{AmountMinor: payload.AmountMinor, Currency: payload.Currency},
			ReferenceNumber:      payload.ReferenceNumber,
			SourceAccountID:      payload.SourceAccountID,
			DestinationAccountID: payload.DestinationAccountID,
			CreatedAt:            payload.CreatedAt,
		}
		if err := p.indexer.IndexTransfer(ctx, transfer); err != nil {
			return fmt.Errorf("audit: index transfer %s: %w", payload.TransferID, err)
		}
	case "transfer.reviewed.v1":
		var payload reviewPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return fmt.Errorf("audit: decode review payload: %w", err)
		}
		if err := p.indexer.UpdateReview(ctx, payload.TransferID, payload.ReviewStatus, payload.ReviewedBy, payload.ReviewedAt); err != nil {
			return fmt.Errorf("audit: update review in search %s: %w", payload.TransferID, err)
		}
	}
	return nil
}
