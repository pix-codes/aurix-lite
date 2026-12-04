package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type fakeTransferExecutor struct {
	transfer domain.Transfer
	errs     []error
	calls    int
	command  TransferCommand
}

func (f *fakeTransferExecutor) Execute(_ context.Context, command TransferCommand) (domain.Transfer, error) {
	f.command = command
	index := f.calls
	f.calls++
	if index < len(f.errs) && f.errs[index] != nil {
		return domain.Transfer{}, f.errs[index]
	}
	return f.transfer, nil
}

func TestTransferValidation(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		amount    int64
		currency  string
		wantError error
	}{
		{"missing key", "", 100, domain.CurrencyUSD, domain.ErrInvalidInput},
		{"long key", strings.Repeat("x", 65), 100, domain.CurrencyUSD, domain.ErrInvalidInput},
		{"zero amount", "key", 0, domain.CurrencyUSD, domain.ErrInvalidAmount},
		{"negative amount", "key", -1, domain.CurrencyUSD, domain.ErrInvalidAmount},
		{"above maximum", "key", domain.MaxAmountMinor + 1, domain.CurrencyUSD, domain.ErrInvalidAmount},
		{"wrong currency", "key", 100, "EUR", domain.ErrInvalidAmount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := &fakeTransferExecutor{}
			_, err := NewTransferUseCase(executor, stubDashboardCache{}).Transfer(context.Background(), 2, 1, tt.key, tt.amount, tt.currency)
			if !errors.Is(err, tt.wantError) {
				t.Errorf("error = %v, want %v", err, tt.wantError)
			}
			if executor.calls != 0 {
				t.Errorf("executor called %d times for invalid input", executor.calls)
			}
		})
	}
}

func TestTransferCommandFingerprint(t *testing.T) {
	executor := &fakeTransferExecutor{transfer: domain.Transfer{ID: "transfer-1"}}
	useCase := NewTransferUseCase(executor, stubDashboardCache{})

	transfer, err := useCase.Transfer(context.Background(), 2, 1, "key-1", 2500, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	if transfer.ID != "transfer-1" {
		t.Errorf("transfer = %+v, want transfer-1", transfer)
	}
	command := executor.command
	if command.SourceUserID != 2 || command.BeneficiaryID != 1 || command.IdempotencyKey != "key-1" {
		t.Errorf("command = %+v, unexpected values", command)
	}
	if command.Amount.AmountMinor != 2500 || command.Amount.Currency != domain.CurrencyUSD {
		t.Errorf("amount = %+v, want 2500 USD", command.Amount)
	}
	if len(command.RequestFingerprint) != 64 {
		t.Errorf("fingerprint = %q, want 64 hex characters", command.RequestFingerprint)
	}

	_, _ = useCase.Transfer(context.Background(), 2, 1, "key-1", 2500, domain.CurrencyUSD)
	if executor.command.RequestFingerprint != command.RequestFingerprint {
		t.Error("identical requests produced different fingerprints")
	}
}

type recordingInvalidator struct {
	calls [][]int64
}

func (r *recordingInvalidator) Invalidate(_ context.Context, ids ...int64) error {
	r.calls = append(r.calls, ids)
	return nil
}

func TestTransferInvalidatesBothDashboards(t *testing.T) {
	executor := &fakeTransferExecutor{transfer: domain.Transfer{ID: "transfer-1", SourceUserID: 2, DestinationUserID: 3}}
	invalidator := &recordingInvalidator{}
	_, err := NewTransferUseCase(executor, invalidator).Transfer(context.Background(), 2, 1, "key", 100, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	if len(invalidator.calls) != 1 || len(invalidator.calls[0]) != 2 || invalidator.calls[0][0] != 2 || invalidator.calls[0][1] != 3 {
		t.Errorf("invalidate calls = %v, want source 2 and destination 3", invalidator.calls)
	}
}

func TestTransferRetriesTransactionConflicts(t *testing.T) {
	executor := &fakeTransferExecutor{
		transfer: domain.Transfer{ID: "transfer-1"},
		errs:     []error{domain.ErrTransactionConflict, domain.ErrTransactionConflict, nil},
	}
	transfer, err := NewTransferUseCase(executor, stubDashboardCache{}).Transfer(context.Background(), 2, 1, "key", 100, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	if transfer.ID != "transfer-1" || executor.calls != 3 {
		t.Errorf("transfer = %+v calls = %d, want success on third attempt", transfer, executor.calls)
	}
}

func TestTransferStopsAfterThreeConflicts(t *testing.T) {
	executor := &fakeTransferExecutor{errs: []error{
		domain.ErrTransactionConflict,
		domain.ErrTransactionConflict,
		domain.ErrTransactionConflict,
	}}
	_, err := NewTransferUseCase(executor, stubDashboardCache{}).Transfer(context.Background(), 2, 1, "key", 100, domain.CurrencyUSD)
	if !errors.Is(err, domain.ErrTransactionConflict) || executor.calls != 3 {
		t.Errorf("error = %v calls = %d, want conflict after three attempts", err, executor.calls)
	}
}
