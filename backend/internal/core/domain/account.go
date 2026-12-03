package domain

type Account struct {
	ID           int64
	UserID       int64
	Number       string
	Currency     string
	BalanceMinor int64
}
