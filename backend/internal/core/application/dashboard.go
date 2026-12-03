package application

import (
	"context"
	"fmt"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

const dashboardRecentLimit = 5

type AccountRepository interface {
	FindByUserID(ctx context.Context, userID int64) (domain.Account, error)
	FindByNumber(ctx context.Context, number string) (domain.Account, error)
	ListRecentTransfers(ctx context.Context, accountID int64, limit int) ([]domain.Transfer, error)
}

type Dashboard struct {
	Account         domain.Account
	RecentTransfers []domain.Transfer
}

type DashboardUseCase struct {
	accounts AccountRepository
}

func NewDashboardUseCase(accounts AccountRepository) *DashboardUseCase {
	return &DashboardUseCase{accounts: accounts}
}

func (u *DashboardUseCase) Get(ctx context.Context, userID int64) (Dashboard, error) {
	account, err := u.accounts.FindByUserID(ctx, userID)
	if err != nil {
		return Dashboard{}, fmt.Errorf("application: dashboard account: %w", err)
	}
	transfers, err := u.accounts.ListRecentTransfers(ctx, account.ID, dashboardRecentLimit)
	if err != nil {
		return Dashboard{}, fmt.Errorf("application: dashboard transfers: %w", err)
	}
	return Dashboard{Account: account, RecentTransfers: transfers}, nil
}
