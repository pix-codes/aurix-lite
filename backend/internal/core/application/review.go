package application

import (
	"context"
	"fmt"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type ReviewRepository interface {
	Review(ctx context.Context, staffUserID int64, transferID string, action domain.ReviewAction) (domain.Transfer, error)
}

type ReviewUseCase struct {
	reviews ReviewRepository
}

func NewReviewUseCase(reviews ReviewRepository) *ReviewUseCase {
	return &ReviewUseCase{reviews: reviews}
}

func (u *ReviewUseCase) Review(ctx context.Context, staffUserID int64, transferID string, action domain.ReviewAction) (domain.Transfer, error) {
	if action != domain.ReviewActionFlag && action != domain.ReviewActionApprove {
		return domain.Transfer{}, domain.ErrInvalidInput
	}
	transfer, err := u.reviews.Review(ctx, staffUserID, transferID, action)
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("application: review transfer: %w", err)
	}
	return transfer, nil
}
