package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type fakeTransactionRepository struct {
	items     []domain.Transfer
	total     int
	filters   TransactionFilters
	accountID *int64
}

func (f *fakeTransactionRepository) List(_ context.Context, filters TransactionFilters, accountID *int64) ([]domain.Transfer, int, error) {
	f.filters = filters
	f.accountID = accountID
	return f.items, f.total, nil
}

func TestCustomerHistory(t *testing.T) {
	transactions := &fakeTransactionRepository{items: []domain.Transfer{{ID: "one"}}, total: 8}
	accounts := &fakeAccountRepository{byUser: domain.Account{ID: 1, UserID: 2}}
	result, err := NewHistoryUseCase(transactions, accounts, nil).CustomerHistory(context.Background(), 2, 0, 100)
	if err != nil {
		t.Fatalf("CustomerHistory: %v", err)
	}
	if result.Page != 1 || result.PageSize != maxPageSize || result.Total != 8 || result.AccountID != 1 {
		t.Errorf("result = %+v, want normalized page and account", result)
	}
	if transactions.accountID == nil || *transactions.accountID != 1 {
		t.Errorf("repository account = %v, want 1", transactions.accountID)
	}
}

func TestStaffHistoryValidation(t *testing.T) {
	now := time.Now()
	later := now.Add(time.Hour)
	invalidStatus := domain.TransferStatus("unknown")
	completed := domain.TransferCompleted
	negative := int64(-1)
	high, low := int64(100), int64(1)

	tests := []struct {
		name    string
		filters TransactionFilters
		wantErr bool
	}{
		{"valid", TransactionFilters{Status: &completed}, false},
		{"invalid status", TransactionFilters{Status: &invalidStatus}, true},
		{"date order", TransactionFilters{From: &later, To: &now}, true},
		{"amount order", TransactionFilters{MinAmount: &high, MaxAmount: &low}, true},
		{"negative amount", TransactionFilters{MinAmount: &negative}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewHistoryUseCase(&fakeTransactionRepository{}, &fakeAccountRepository{}, nil).StaffHistory(context.Background(), tt.filters)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("error = %v, want ErrInvalidInput", err)
			}
		})
	}
}
