package application

import (
	"context"
	"testing"
	"time"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type fakeEventRepository struct {
	newEvent bool
	err      error
}

func (f fakeEventRepository) Record(context.Context, Event) (bool, error) {
	return f.newEvent, f.err
}

type fakeIndexer struct {
	calls   int
	updates int
}

func (f *fakeIndexer) IndexTransfer(context.Context, domain.Transfer) error {
	f.calls++
	return nil
}

func (f *fakeIndexer) UpdateReview(context.Context, string, domain.ReviewStatus, int64, time.Time) error {
	f.updates++
	return nil
}

func TestProcessorIndexesCompletedEvents(t *testing.T) {
	completed := Event{
		ID:   "event-1",
		Type: "transfer.completed.v1",
		Payload: []byte(`{"transfer_id":"transfer-1","source_account_id":1,"destination_account_id":2,
			"beneficiary_name":"Bob","amount_minor":1000,"currency":"USD","reference_number":"REF-1"}`),
	}
	review := Event{ID: "event-2", Type: "transfer.reviewed.v1", Payload: []byte(`{"transfer_id":"transfer-1"}`)}

	indexer := &fakeIndexer{}
	processor := NewProcessor(fakeEventRepository{newEvent: true}, indexer)
	if err := processor.Process(context.Background(), completed); err != nil {
		t.Fatalf("completed: %v", err)
	}
	if err := processor.Process(context.Background(), review); err != nil {
		t.Fatalf("review: %v", err)
	}
	if indexer.calls != 1 || indexer.updates != 1 {
		t.Errorf("index/update calls = %d/%d, want 1/1", indexer.calls, indexer.updates)
	}

	duplicateIndexer := &fakeIndexer{}
	duplicateProcessor := NewProcessor(fakeEventRepository{newEvent: false}, duplicateIndexer)
	if err := duplicateProcessor.Process(context.Background(), completed); err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	if duplicateIndexer.calls != 1 {
		t.Errorf("duplicate index calls = %d, want 1 for retry safety", duplicateIndexer.calls)
	}
}
