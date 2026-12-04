package application

import (
	"context"
	"errors"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type fakeReviewRepository struct {
	transfer domain.Transfer
	err      error
	staffID  int64
	action   domain.ReviewAction
	calls    int
}

func (f *fakeReviewRepository) Review(_ context.Context, staffUserID int64, _ string, action domain.ReviewAction) (domain.Transfer, error) {
	f.calls++
	f.staffID = staffUserID
	f.action = action
	return f.transfer, f.err
}

func TestReviewUseCase(t *testing.T) {
	repository := &fakeReviewRepository{transfer: domain.Transfer{ID: "transfer-1", ReviewStatus: domain.ReviewFlagged}}
	transfer, err := NewReviewUseCase(repository).Review(context.Background(), 1, "transfer-1", domain.ReviewActionFlag)
	if err != nil {
		t.Fatalf("Review: %v", err)
	}
	if transfer.ID != "transfer-1" || repository.staffID != 1 || repository.action != domain.ReviewActionFlag {
		t.Errorf("transfer/repository = %+v %+v, unexpected values", transfer, repository)
	}

	_, err = NewReviewUseCase(repository).Review(context.Background(), 1, "transfer-1", domain.ReviewAction("close"))
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
	if repository.calls != 1 {
		t.Errorf("repository calls = %d, invalid action must not reach repository", repository.calls)
	}
}
