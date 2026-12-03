package application

import (
	"context"
	"errors"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type fakeBeneficiaryRepository struct {
	items     []domain.Beneficiary
	createErr error
	deleteErr error
}

func (f *fakeBeneficiaryRepository) ListActive(context.Context, int64) ([]domain.Beneficiary, error) {
	return f.items, nil
}

func (f *fakeBeneficiaryRepository) Create(_ context.Context, beneficiary domain.Beneficiary) (domain.Beneficiary, error) {
	if f.createErr != nil {
		return domain.Beneficiary{}, f.createErr
	}
	beneficiary.ID = 10
	return beneficiary, nil
}

func (f *fakeBeneficiaryRepository) SoftDelete(context.Context, int64, int64) error {
	return f.deleteErr
}

func TestBeneficiaryList(t *testing.T) {
	repository := &fakeBeneficiaryRepository{items: []domain.Beneficiary{{ID: 1, Name: "Bob"}}}
	items, err := NewBeneficiaryUseCase(repository, &fakeAccountRepository{}).List(context.Background(), 2)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 1 || items[0].Name != "Bob" {
		t.Errorf("items = %+v, want Bob", items)
	}
}

func TestBeneficiaryAdd(t *testing.T) {
	owner := domain.Account{ID: 1, UserID: 2}
	recipient := domain.Account{ID: 2, UserID: 3}

	tests := []struct {
		name        string
		inputName   string
		number      string
		byUserErr   error
		byNumberErr error
		createErr   error
		wantErr     error
	}{
		{name: "valid", inputName: " Bob Customer ", number: "1000000002"},
		{name: "missing name", inputName: " ", number: "1000000002", wantErr: domain.ErrInvalidInput},
		{name: "missing account", inputName: "Bob", number: " ", wantErr: domain.ErrInvalidInput},
		{name: "recipient not found", inputName: "Bob", number: "999", byNumberErr: domain.ErrAccountNotFound, wantErr: domain.ErrAccountNotFound},
		{name: "owner not found", inputName: "Bob", number: "1000000002", byUserErr: domain.ErrAccountNotFound, wantErr: domain.ErrAccountNotFound},
		{name: "duplicate", inputName: "Bob", number: "1000000002", createErr: domain.ErrDuplicateBeneficiary, wantErr: domain.ErrDuplicateBeneficiary},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			accounts := &fakeAccountRepository{byUser: owner, byUserErr: tt.byUserErr, byNumber: recipient, byNumberErr: tt.byNumberErr}
			repository := &fakeBeneficiaryRepository{createErr: tt.createErr}
			beneficiary, err := NewBeneficiaryUseCase(repository, accounts).Add(context.Background(), 2, tt.inputName, tt.number)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Add: %v", err)
			}
			if beneficiary.ID != 10 || beneficiary.Name != "Bob Customer" {
				t.Errorf("beneficiary = %+v, want trimmed Bob Customer with id 10", beneficiary)
			}
		})
	}
}

func TestBeneficiaryAddRejectsOwnAccount(t *testing.T) {
	account := domain.Account{ID: 1, UserID: 2, Number: "1000000001"}
	accounts := &fakeAccountRepository{byUser: account, byNumber: account}
	_, err := NewBeneficiaryUseCase(&fakeBeneficiaryRepository{}, accounts).Add(context.Background(), 2, "Me", "1000000001")
	if !errors.Is(err, domain.ErrSelfTransfer) {
		t.Errorf("error = %v, want ErrSelfTransfer", err)
	}
}

func TestBeneficiaryDelete(t *testing.T) {
	repository := &fakeBeneficiaryRepository{}
	if err := NewBeneficiaryUseCase(repository, &fakeAccountRepository{}).Delete(context.Background(), 2, 1); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	repository.deleteErr = domain.ErrBeneficiaryMissing
	if err := NewBeneficiaryUseCase(repository, &fakeAccountRepository{}).Delete(context.Background(), 2, 99); !errors.Is(err, domain.ErrBeneficiaryMissing) {
		t.Errorf("error = %v, want ErrBeneficiaryMissing", err)
	}
}
