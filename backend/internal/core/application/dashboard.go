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

type DashboardCache interface {
	Get(ctx context.Context, userID int64) (Dashboard, bool)
	Set(ctx context.Context, userID int64, dashboard Dashboard) error
	Invalidate(ctx context.Context, userIDs ...int64) error
}

type DashboardUseCase struct {
	accounts AccountRepository
	cache    DashboardCache
}

func NewDashboardUseCase(accounts AccountRepository, cache DashboardCache) *DashboardUseCase {
	return &DashboardUseCase{accounts: accounts, cache: cache}
}

func (u *DashboardUseCase) Get(ctx context.Context, userID int64) (Dashboard, error) {
	if cached, ok := u.cache.Get(ctx, userID); ok {
		return cached, nil
	}
	account, err := u.accounts.FindByUserID(ctx, userID)
	if err != nil {
		return Dashboard{}, fmt.Errorf("application: dashboard account: %w", err)
	}
	transfers, err := u.accounts.ListRecentTransfers(ctx, account.ID, dashboardRecentLimit)
	if err != nil {
		return Dashboard{}, fmt.Errorf("application: dashboard transfers: %w", err)
	}
	dashboard := Dashboard{Account: account, RecentTransfers: transfers}
	_ = u.cache.Set(ctx, userID, dashboard) // infrastructure logs cache failures; PostgreSQL result stands.
	return dashboard, nil
}
