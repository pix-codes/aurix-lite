package application

import (
	"context"
	"fmt"
	"time"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

const (
	defaultPageSize = 20
	maxPageSize     = 50
)

type TransactionFilters struct {
	From      *time.Time
	To        *time.Time
	Status    *domain.TransferStatus
	MinAmount *int64
	MaxAmount *int64
	Page      int
	PageSize  int
}

type TransactionList struct {
	Items     []domain.Transfer
	AccountID int64
	Page      int
	PageSize  int
	Total     int
}

type TransactionRepository interface {
	List(ctx context.Context, filters TransactionFilters, accountID *int64) ([]domain.Transfer, int, error)
}

type TransactionSearch interface {
	Search(ctx context.Context, accountID int64, query string, page, pageSize int) ([]domain.Transfer, int, error)
}

type HistoryUseCase struct {
	transactions TransactionRepository
	accounts     AccountRepository
	search       TransactionSearch
}

func NewHistoryUseCase(transactions TransactionRepository, accounts AccountRepository, search TransactionSearch) *HistoryUseCase {
	return &HistoryUseCase{transactions: transactions, accounts: accounts, search: search}
}

func (u *HistoryUseCase) CustomerHistory(ctx context.Context, userID int64, page, pageSize int) (TransactionList, error) {
	account, err := u.accounts.FindByUserID(ctx, userID)
	if err != nil {
		return TransactionList{}, fmt.Errorf("application: history account: %w", err)
	}
	page, pageSize = normalizePagination(page, pageSize)
	result, err := u.list(ctx, TransactionFilters{Page: page, PageSize: pageSize}, &account.ID)
	result.AccountID = account.ID
	return result, err
}

func (u *HistoryUseCase) Search(ctx context.Context, userID int64, query string, page, pageSize int) (TransactionList, error) {
	account, err := u.accounts.FindByUserID(ctx, userID)
	if err != nil {
		return TransactionList{}, fmt.Errorf("application: search account: %w", err)
	}
	page, pageSize = normalizePagination(page, pageSize)
	items, total, err := u.search.Search(ctx, account.ID, query, page, pageSize)
	if err != nil {
		return TransactionList{}, fmt.Errorf("application: search transactions: %w", err)
	}
	return TransactionList{Items: items, AccountID: account.ID, Page: page, PageSize: pageSize, Total: total}, nil
}

func (u *HistoryUseCase) StaffHistory(ctx context.Context, filters TransactionFilters) (TransactionList, error) {
	filters.Page, filters.PageSize = normalizePagination(filters.Page, filters.PageSize)
	if filters.Status != nil {
		switch *filters.Status {
		case domain.TransferPending, domain.TransferCompleted, domain.TransferFailed:
		default:
			return TransactionList{}, domain.ErrInvalidInput
		}
	}
	if filters.From != nil && filters.To != nil && filters.From.After(*filters.To) {
		return TransactionList{}, domain.ErrInvalidInput
	}
	if filters.MinAmount != nil && filters.MaxAmount != nil && *filters.MinAmount > *filters.MaxAmount {
		return TransactionList{}, domain.ErrInvalidInput
	}
	if filters.MinAmount != nil && *filters.MinAmount < 0 || filters.MaxAmount != nil && *filters.MaxAmount < 0 {
		return TransactionList{}, domain.ErrInvalidInput
	}
	return u.list(ctx, filters, nil)
}

func (u *HistoryUseCase) list(ctx context.Context, filters TransactionFilters, accountID *int64) (TransactionList, error) {
	items, total, err := u.transactions.List(ctx, filters, accountID)
	if err != nil {
		return TransactionList{}, fmt.Errorf("application: list transactions: %w", err)
	}
	return TransactionList{Items: items, Page: filters.Page, PageSize: filters.PageSize, Total: total}, nil
}

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return page, pageSize
}
