package application

import (
	"context"
	"fmt"
)

type Event struct {
	ID      string
	Type    string
	Payload []byte
}

type EventRepository interface {
	Record(ctx context.Context, event Event) (bool, error)
}

type Processor struct {
	events EventRepository
}

func NewProcessor(events EventRepository) *Processor {
	return &Processor{events: events}
}

func (p *Processor) Process(ctx context.Context, event Event) error {
	if _, err := p.events.Record(ctx, event); err != nil {
		return fmt.Errorf("audit: process event %s: %w", event.ID, err)
	}
	return nil
}
