package events

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Event struct {
	ID         string
	Type       string
	Payload    []byte
	OccurredAt time.Time
}

type Store interface {
	Pending(ctx context.Context, limit int) ([]Event, error)
	MarkPublished(ctx context.Context, eventID string) error
}

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) Pending(ctx context.Context, limit int) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT event_id, event_type, payload, occurred_at FROM outbox
		 WHERE published_at IS NULL ORDER BY id LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("events: pending outbox: %w", err)
	}
	defer rows.Close()

	events := make([]Event, 0, limit)
	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.ID, &event.Type, &event.Payload, &event.OccurredAt); err != nil {
			return nil, fmt.Errorf("events: scan outbox: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("events: iterate outbox: %w", err)
	}
	return events, nil
}

func (s *PostgresStore) MarkPublished(ctx context.Context, eventID string) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE outbox SET published_at = now() WHERE event_id = $1`, eventID); err != nil {
		return fmt.Errorf("events: mark published: %w", err)
	}
	return nil
}
