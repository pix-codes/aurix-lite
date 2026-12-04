package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type transferReviewedEvent struct {
	Version      int                 `json:"version"`
	TransferID   string              `json:"transfer_id"`
	ReviewStatus domain.ReviewStatus `json:"review_status"`
	ReviewedBy   int64               `json:"reviewed_by"`
	ReviewedAt   time.Time           `json:"reviewed_at"`
}

func (r *TransferRepository) Review(
	ctx context.Context,
	staffUserID int64,
	transferID string,
	action domain.ReviewAction,
) (domain.Transfer, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Transfer{}, transferError("begin review", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	transfer, err := scanTransfer(tx.QueryRowContext(ctx,
		`SELECT `+transferColumns+` FROM transfers WHERE id = $1 FOR UPDATE`,
		transferID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Transfer{}, domain.ErrTransferNotFound
	}
	if err != nil {
		return domain.Transfer{}, transferError("lock transfer for review", err)
	}

	changed, err := transfer.ApplyReview(action, staffUserID, time.Now().UTC())
	if err != nil {
		return domain.Transfer{}, err
	}
	if !changed {
		return transfer, nil
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE transfers SET review_status = $1, reviewed_by = $2, reviewed_at = $3, updated_at = $4 WHERE id = $5`,
		transfer.ReviewStatus, transfer.ReviewedBy, transfer.ReviewedAt, transfer.UpdatedAt, transfer.ID,
	); err != nil {
		return domain.Transfer{}, transferError("update transfer review", err)
	}

	payload, err := json.Marshal(transferReviewedEvent{
		Version:      1,
		TransferID:   transfer.ID,
		ReviewStatus: transfer.ReviewStatus,
		ReviewedBy:   staffUserID,
		ReviewedAt:   *transfer.ReviewedAt,
	})
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("postgres: encode review event: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO outbox (event_id, aggregate_id, event_type, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), transfer.ID, "transfer.reviewed.v1", payload,
	); err != nil {
		return domain.Transfer{}, transferError("insert review outbox", err)
	}

	if err := tx.Commit(); err != nil {
		return domain.Transfer{}, transferError("commit review", err)
	}
	committed = true
	return transfer, nil
}
