package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) FindByUserID(ctx context.Context, userID int64) (domain.Account, error) {
	var account domain.Account
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, account_number, currency_code, balance_minor FROM accounts WHERE user_id = $1`,
		userID,
	).Scan(&account.ID, &account.UserID, &account.Number, &account.Currency, &account.BalanceMinor)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, fmt.Errorf("postgres: find account by user: %w", err)
	}
	return account, nil
}

func (r *AccountRepository) FindByNumber(ctx context.Context, number string) (domain.Account, error) {
	var account domain.Account
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, account_number, currency_code, balance_minor FROM accounts WHERE account_number = $1`,
		number,
	).Scan(&account.ID, &account.UserID, &account.Number, &account.Currency, &account.BalanceMinor)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, fmt.Errorf("postgres: find account by number: %w", err)
	}
	return account, nil
}

func (r *AccountRepository) ListRecentTransfers(ctx context.Context, accountID int64, limit int) ([]domain.Transfer, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+transferColumns+` FROM transfers
		 WHERE source_account_id = $1 OR destination_account_id = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2`,
		accountID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("postgres: list recent transfers: %w", err)
	}
	defer rows.Close()

	transfers := make([]domain.Transfer, 0, limit)
	for rows.Next() {
		transfer, err := scanTransfer(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres: scan transfer: %w", err)
		}
		transfers = append(transfers, transfer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate transfers: %w", err)
	}
	return transfers, nil
}
