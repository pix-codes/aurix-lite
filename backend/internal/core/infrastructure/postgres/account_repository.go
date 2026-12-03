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
		`SELECT id, idempotency_key, source_account_id, destination_account_id,
		        beneficiary_name, amount_minor, currency_code, reference_number,
		        status, review_status, reviewed_by, created_at, updated_at
		 FROM transfers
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
		var transfer domain.Transfer
		var amountMinor int64
		if err := rows.Scan(
			&transfer.ID, &transfer.IdempotencyKey, &transfer.SourceAccountID, &transfer.DestinationAccountID,
			&transfer.BeneficiaryName, &amountMinor, &transfer.Amount.Currency, &transfer.ReferenceNumber,
			&transfer.Status, &transfer.ReviewStatus, &transfer.ReviewedBy, &transfer.CreatedAt, &transfer.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres: scan transfer: %w", err)
		}
		transfer.Amount.AmountMinor = amountMinor
		transfers = append(transfers, transfer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate transfers: %w", err)
	}
	return transfers, nil
}
