package domain

import (
	"errors"
	"testing"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name       string
		amount     int64
		currency   string
		wantAmount int64
		wantErr    bool
	}{
		{"minimum", 1, CurrencyUSD, 1, false},
		{"typical", 2500, CurrencyUSD, 2500, false},
		{"maximum", MaxAmountMinor, CurrencyUSD, MaxAmountMinor, false},
		{"zero", 0, CurrencyUSD, 0, true},
		{"negative", -1, CurrencyUSD, 0, true},
		{"above maximum", MaxAmountMinor + 1, CurrencyUSD, 0, true},
		{"wrong currency", 100, "EUR", 0, true},
		{"empty currency", 100, "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewMoney(tt.amount, tt.currency)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewMoney(%d, %q) error = %v, wantErr %v", tt.amount, tt.currency, err, tt.wantErr)
			}
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidAmount) {
					t.Errorf("error = %v, want ErrInvalidAmount", err)
				}
				return
			}
			if got.AmountMinor != tt.wantAmount || got.Currency != CurrencyUSD {
				t.Errorf("money = %+v, want amount %d and %s", got, tt.wantAmount, CurrencyUSD)
			}
		})
	}
}
