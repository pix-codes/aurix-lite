package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/parakram/aurixpay-lite/backend/internal/audit/application"
)

type EventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

type transferCompletedPayload struct {
	TransferID        string `json:"transfer_id"`
	DestinationUserID int64  `json:"destination_user_id"`
	AmountMinor       int64  `json:"amount_minor"`
	Currency          string `json:"currency"`
	ReferenceNumber   string `json:"reference_number"`
}

type transferReviewedPayload struct {
	TransferID string `json:"transfer_id"`
}

func (r *EventRepository) Record(ctx context.Context, event application.Event) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("audit: begin event: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	transferID := event.ID
	var insertedID int64
	err = tx.QueryRowContext(ctx,
		`INSERT INTO audit_log (event_id, transfer_id, event_type, payload)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (event_id) DO NOTHING
		 RETURNING id`,
		event.ID, transferID, event.Type, event.Payload,
	).Scan(&insertedID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("audit: insert audit log: %w", err)
	}

	switch event.Type {
	case "transfer.completed.v1":
		var payload transferCompletedPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return false, fmt.Errorf("audit: decode transfer payload: %w", err)
		}
		if payload.DestinationUserID > 0 {
			message := fmt.Sprintf("You received %s %s (reference %s)",
				formatMinorUnits(payload.AmountMinor), payload.Currency, payload.ReferenceNumber)
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO notifications (user_id, transfer_id, message)
				 VALUES ($1, $2, $3)
				 ON CONFLICT (user_id, transfer_id) DO NOTHING`,
				payload.DestinationUserID, payload.TransferID, message,
			); err != nil {
				return false, fmt.Errorf("audit: insert notification: %w", err)
			}
		}
	case "transfer.reviewed.v1":
		var payload transferReviewedPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return false, fmt.Errorf("audit: decode review payload: %w", err)
		}
	default:
		// Unknown event types are recorded for audit but produce no notification.
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("audit: commit event: %w", err)
	}
	committed = true
	return true, nil
}

func formatMinorUnits(amount int64) string {
	return fmt.Sprintf("%d.%02d", amount/100, amount%100)
}
