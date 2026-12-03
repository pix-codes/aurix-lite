package domain

import "fmt"

const (
	CurrencyUSD    = "USD"
	MinAmountMinor = int64(1)
	MaxAmountMinor = int64(100_000_000)
)

type Money struct {
	AmountMinor int64
	Currency    string
}

func NewMoney(amountMinor int64, currency string) (Money, error) {
	if amountMinor < MinAmountMinor || amountMinor > MaxAmountMinor {
		return Money{}, fmt.Errorf("%w: amount %d outside [%d, %d]", ErrInvalidAmount, amountMinor, MinAmountMinor, MaxAmountMinor)
	}
	if currency != CurrencyUSD {
		return Money{}, fmt.Errorf("%w: unsupported currency %q", ErrInvalidAmount, currency)
	}
	return Money{AmountMinor: amountMinor, Currency: currency}, nil
}
