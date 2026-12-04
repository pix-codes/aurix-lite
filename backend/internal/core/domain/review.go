package domain

import "time"

type ReviewAction string

const (
	ReviewActionFlag    ReviewAction = "flag"
	ReviewActionApprove ReviewAction = "approve"
)

func (t *Transfer) ApplyReview(action ReviewAction, staffUserID int64, now time.Time) (bool, error) {
	if action == ReviewActionFlag && t.ReviewStatus == ReviewFlagged {
		return false, nil
	}
	if action == ReviewActionApprove && t.ReviewStatus == ReviewApproved {
		return false, nil
	}

	switch {
	case action == ReviewActionFlag && t.ReviewStatus == ReviewNone:
		t.ReviewStatus = ReviewFlagged
	case action == ReviewActionApprove && t.ReviewStatus == ReviewFlagged:
		t.ReviewStatus = ReviewApproved
	default:
		return false, ErrInvalidReviewTransition
	}

	t.ReviewedBy = &staffUserID
	t.ReviewedAt = &now
	t.UpdatedAt = now
	return true, nil
}
