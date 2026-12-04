package application

import (
	"context"
	"errors"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type fakeAccountRepository struct {
	byUser      domain.Account
	byUserErr   error
	byNumber    domain.Account
	byNumberErr error
	transfers   []domain.Transfer
	transferErr error
	lastLimit   int
}

func (f *fakeAccountRepository) FindByUserID(context.Context, int64) (domain.Account, error) {
	return f.byUser, f.byUserErr
}

func (f *fakeAccountRepository) FindByNumber(context.Context, string) (domain.Account, error) {
	return f.byNumber, f.byNumberErr
}

func (f *fakeAccountRepository) ListRecentTransfers(_ context.Context, _ int64, limit int) ([]domain.Transfer, error) {
	f.lastLimit = limit
	return f.transfers, f.transferErr
}

type stubDashboardCache struct{}

func (stubDashboardCache) Get(context.Context, int64) (Dashboard, bool) { return Dashboard{}, false }
func (stubDashboardCache) Set(context.Context, int64, Dashboard) error  { return nil }
func (stubDashboardCache) Invalidate(context.Context, ...int64) error   { return nil }

func TestDashboardGet(t *testing.T) {
	account := domain.Account{ID: 1, UserID: 2, Number: "1000000001", Currency: "USD", BalanceMinor: 100000}
	transfers := []domain.Transfer{{ID: "one"}, {ID: "two"}}
	repository := &fakeAccountRepository{byUser: account, transfers: transfers}
	useCase := NewDashboardUseCase(repository, stubDashboardCache{})

	result, err := useCase.Get(context.Background(), 2)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if result.Account.BalanceMinor != 100000 || len(result.RecentTransfers) != 2 {
		t.Errorf("dashboard = %+v, want balance 100000 and two transfers", result)
	}
	if repository.lastLimit != dashboardRecentLimit {
		t.Errorf("limit = %d, want %d", repository.lastLimit, dashboardRecentLimit)
	}
}

type populatedCache struct{ dashboard Dashboard }

func (c populatedCache) Get(context.Context, int64) (Dashboard, bool) { return c.dashboard, true }
func (populatedCache) Set(context.Context, int64, Dashboard) error    { return nil }
func (populatedCache) Invalidate(context.Context, ...int64) error     { return nil }

func TestDashboardCacheHitSkipsDatabase(t *testing.T) {
	cached := Dashboard{Account: domain.Account{ID: 1, BalanceMinor: 555}}
	repository := &fakeAccountRepository{byUserErr: domain.ErrAccountNotFound}
	result, err := NewDashboardUseCase(repository, populatedCache{dashboard: cached}).Get(context.Background(), 2)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if result.Account.BalanceMinor != 555 {
		t.Errorf("balance = %d, want cached 555", result.Account.BalanceMinor)
	}
}

type failingCache struct{}

func (failingCache) Get(context.Context, int64) (Dashboard, bool) { return Dashboard{}, false }
func (failingCache) Set(context.Context, int64, Dashboard) error  { return errors.New("redis down") }
func (failingCache) Invalidate(context.Context, ...int64) error   { return errors.New("redis down") }

func TestDashboardCacheFailureStillUsesPostgres(t *testing.T) {
	account := domain.Account{ID: 1, UserID: 2, BalanceMinor: 100000}
	repository := &fakeAccountRepository{byUser: account}
	result, err := NewDashboardUseCase(repository, failingCache{}).Get(context.Background(), 2)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if result.Account.BalanceMinor != 100000 {
		t.Errorf("balance = %d, want PostgreSQL value", result.Account.BalanceMinor)
	}
}

func TestDashboardAccountMissing(t *testing.T) {
	repository := &fakeAccountRepository{byUserErr: domain.ErrAccountNotFound}
	_, err := NewDashboardUseCase(repository, stubDashboardCache{}).Get(context.Background(), 99)
	if !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("error = %v, want ErrAccountNotFound", err)
	}
}
