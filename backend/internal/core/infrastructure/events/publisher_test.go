package events

import (
	"context"
	"errors"
	"log/slog"
	"testing"
)

type fakeStore struct {
	events []Event
	marked []string
}

func (f *fakeStore) Pending(context.Context, int) ([]Event, error) {
	return f.events, nil
}

func (f *fakeStore) MarkPublished(_ context.Context, eventID string) error {
	f.marked = append(f.marked, eventID)
	return nil
}

type fakeStream struct {
	published []Event
	err       error
}

func (f *fakeStream) Publish(_ context.Context, event Event) error {
	if f.err != nil {
		return f.err
	}
	f.published = append(f.published, event)
	return nil
}

func TestPublishBatch(t *testing.T) {
	store := &fakeStore{events: []Event{{ID: "one"}, {ID: "two"}}}
	stream := &fakeStream{}
	publisher := NewPublisher(store, stream, slog.Default())

	if err := publisher.publishBatch(context.Background()); err != nil {
		t.Fatalf("publishBatch: %v", err)
	}
	if len(stream.published) != 2 || len(store.marked) != 2 {
		t.Errorf("published/marked = %d/%d, want 2/2", len(stream.published), len(store.marked))
	}
	if store.marked[0] != "one" || store.marked[1] != "two" {
		t.Errorf("marked = %v, want ordered event IDs", store.marked)
	}
}

func TestPublishBatchStopsOnStreamFailure(t *testing.T) {
	store := &fakeStore{events: []Event{{ID: "one"}}}
	stream := &fakeStream{err: errors.New("redis unavailable")}
	publisher := NewPublisher(store, stream, slog.Default())

	if err := publisher.publishBatch(context.Background()); err == nil {
		t.Fatal("expected publish error")
	}
	if len(store.marked) != 0 {
		t.Error("event was marked published despite stream failure")
	}
}
