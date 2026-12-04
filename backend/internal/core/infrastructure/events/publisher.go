package events

import (
	"context"
	"log/slog"
	"time"
)

const outboxBatchSize = 50

type Publisher struct {
	store  Store
	stream Stream
	log    *slog.Logger
}

func NewPublisher(store Store, stream Stream, log *slog.Logger) *Publisher {
	return &Publisher{store: store, stream: stream, log: log}
}

func (p *Publisher) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := p.publishBatch(ctx); err != nil {
			p.log.Error("outbox publish batch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *Publisher) publishBatch(ctx context.Context) error {
	events, err := p.store.Pending(ctx, outboxBatchSize)
	if err != nil {
		return err
	}
	for _, event := range events {
		if err := p.stream.Publish(ctx, event); err != nil {
			return err
		}
		if err := p.store.MarkPublished(ctx, event.ID); err != nil {
			return err
		}
	}
	return nil
}
