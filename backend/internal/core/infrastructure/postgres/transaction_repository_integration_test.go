//go:build integration

package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

func TestIntegrationCustomerHistoryPagination(t *testing.T) {
	db, _ := resetTransferTestDB(t)
	repository := NewTransactionRepository(db)
	accountID := int64(1)

	firstPage, total, err := repository.List(context.Background(), application.TransactionFilters{Page: 1, PageSize: 3}, &accountID)
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if total != 8 || len(firstPage) != 3 || firstPage[0].ID != "00000000-0000-0000-0000-000000000008" {
		t.Errorf("first page total/items = %d/%d, want 8/3 with newest first", total, len(firstPage))
	}
	lastPage, total, err := repository.List(context.Background(), application.TransactionFilters{Page: 3, PageSize: 3}, &accountID)
	if err != nil {
		t.Fatalf("last page: %v", err)
	}
	if total != 8 || len(lastPage) != 2 {
		t.Errorf("last page total/items = %d/%d, want 8/2", total, len(lastPage))
	}
}

func TestIntegrationStaffHistoryFilters(t *testing.T) {
	db, _ := resetTransferTestDB(t)
	repository := NewTransactionRepository(db)
	completed := domain.TransferCompleted
	minimum, maximum := int64(1000), int64(5000)

	_, total, err := repository.List(context.Background(), application.TransactionFilters{
		Status: &completed, Page: 1, PageSize: 20,
	}, nil)
	if err != nil {
		t.Fatalf("status filter: %v", err)
	}
	if total != 6 {
		t.Errorf("completed total = %d, want 6", total)
	}

	items, total, err := repository.List(context.Background(), application.TransactionFilters{
		Status: &completed, MinAmount: &minimum, MaxAmount: &maximum, Page: 1, PageSize: 20,
	}, nil)
	if err != nil {
		t.Fatalf("amount filter: %v", err)
	}
	if total != 3 || len(items) != 3 {
		t.Errorf("filtered total/items = %d/%d, want 3/3", total, len(items))
	}
	for _, item := range items {
		if item.Amount.AmountMinor < minimum || item.Amount.AmountMinor > maximum || item.Status != completed {
			t.Errorf("item violates filters: %+v", item)
		}
	}

	from := time.Now().AddDate(0, 0, -2).Add(-time.Hour)
	to := time.Now().AddDate(0, 0, 1)
	_, total, err = repository.List(context.Background(), application.TransactionFilters{
		From: &from, To: &to, Page: 1, PageSize: 20,
	}, nil)
	if err != nil {
		t.Fatalf("date filter: %v", err)
	}
	if total != 2 {
		t.Errorf("date-filtered total = %d, want 2", total)
	}
}

func TestIntegrationReviewTransitions(t *testing.T) {
	db, _ := resetTransferTestDB(t)
	repository := NewTransferRepository(db)
	transferID := "00000000-0000-0000-0000-000000000001"

	flagged, err := repository.Review(context.Background(), 1, transferID, domain.ReviewActionFlag)
	if err != nil {
		t.Fatalf("flag: %v", err)
	}
	if flagged.ReviewStatus != domain.ReviewFlagged || flagged.Status != domain.TransferCompleted {
		t.Errorf("flagged = %+v, want flagged review with completed financial status", flagged)
	}
	if flagged.ReviewedBy == nil || *flagged.ReviewedBy != 1 || flagged.ReviewedAt == nil {
		t.Error("review audit fields missing")
	}
	if accountBalance(t, db, 1) != 100000 || accountBalance(t, db, 2) != 100000 {
		t.Error("review changed account balances")
	}
	if rowCount(t, db, `SELECT count(*) FROM outbox WHERE event_type = 'transfer.reviewed.v1'`) != 1 {
		t.Error("expected one review audit event")
	}

	if _, err := repository.Review(context.Background(), 1, transferID, domain.ReviewActionFlag); err != nil {
		t.Fatalf("idempotent reflag: %v", err)
	}
	if rowCount(t, db, `SELECT count(*) FROM outbox WHERE event_type = 'transfer.reviewed.v1'`) != 1 {
		t.Error("idempotent reflag emitted a duplicate audit event")
	}

	approved, err := repository.Review(context.Background(), 1, transferID, domain.ReviewActionApprove)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if approved.ReviewStatus != domain.ReviewApproved {
		t.Errorf("status = %s, want approved", approved.ReviewStatus)
	}
	if _, err := repository.Review(context.Background(), 1, transferID, domain.ReviewActionFlag); !errors.Is(err, domain.ErrInvalidReviewTransition) {
		t.Errorf("approved reflag error = %v, want ErrInvalidReviewTransition", err)
	}
	if rowCount(t, db, `SELECT count(*) FROM outbox WHERE event_type = 'transfer.reviewed.v1'`) != 2 {
		t.Error("unexpected audit event count after transitions")
	}

	_, err = repository.Review(context.Background(), 1, "00000000-0000-0000-0000-000000000004", domain.ReviewActionApprove)
	if !errors.Is(err, domain.ErrInvalidReviewTransition) {
		t.Errorf("approve-none error = %v, want ErrInvalidReviewTransition", err)
	}
	_, err = repository.Review(context.Background(), 1, "99999999-9999-9999-9999-999999999999", domain.ReviewActionFlag)
	if !errors.Is(err, domain.ErrTransferNotFound) {
		t.Errorf("missing transfer error = %v, want ErrTransferNotFound", err)
	}
}
