package domain

import (
	"errors"
	"testing"
	"time"
)

func TestApplyReviewTransitions(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name       string
		initial    ReviewStatus
		action     ReviewAction
		want       ReviewStatus
		wantChange bool
		wantErr    bool
	}{
		{"none to flagged", ReviewNone, ReviewActionFlag, ReviewFlagged, true, false},
		{"flag is idempotent", ReviewFlagged, ReviewActionFlag, ReviewFlagged, false, false},
		{"flagged to approved", ReviewFlagged, ReviewActionApprove, ReviewApproved, true, false},
		{"approve is idempotent", ReviewApproved, ReviewActionApprove, ReviewApproved, false, false},
		{"approved cannot be reflagged", ReviewApproved, ReviewActionFlag, ReviewApproved, false, true},
		{"none cannot be approved", ReviewNone, ReviewActionApprove, ReviewNone, false, true},
		{"unknown action", ReviewNone, ReviewAction("close"), ReviewNone, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transfer := Transfer{ReviewStatus: tt.initial, Status: TransferCompleted}
			changed, err := transfer.ApplyReview(tt.action, 1, now)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, ErrInvalidReviewTransition) {
				t.Errorf("error = %v, want ErrInvalidReviewTransition", err)
			}
			if changed != tt.wantChange || transfer.ReviewStatus != tt.want {
				t.Errorf("changed = %v status = %s, want %v %s", changed, transfer.ReviewStatus, tt.wantChange, tt.want)
			}
			if transfer.Status != TransferCompleted {
				t.Error("review changed financial status")
			}
			if tt.wantChange {
				if transfer.ReviewedBy == nil || *transfer.ReviewedBy != 1 || transfer.ReviewedAt == nil {
					t.Error("review audit fields were not set")
				}
			} else if transfer.ReviewedBy != nil || transfer.ReviewedAt != nil {
				t.Error("idempotent review rewrote audit fields")
			}
		})
	}
}
