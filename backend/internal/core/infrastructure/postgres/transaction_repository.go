package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) List(
	ctx context.Context,
	filters application.TransactionFilters,
	accountID *int64,
) ([]domain.Transfer, int, error) {
	where, args := transactionWhere(filters, accountID)

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM transfers`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("postgres: count transactions: %w", err)
	}

	listArgs := append([]any{}, args...)
	listArgs = append(listArgs, filters.PageSize, (filters.Page-1)*filters.PageSize)
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+transferColumns+` FROM transfers`+where+
			fmt.Sprintf(` ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2),
		listArgs...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("postgres: list transactions: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Transfer, 0, filters.PageSize)
	for rows.Next() {
		transfer, err := scanTransfer(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("postgres: scan transaction: %w", err)
		}
		items = append(items, transfer)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("postgres: iterate transactions: %w", err)
	}
	return items, total, nil
}

func (r *TransactionRepository) All(ctx context.Context) ([]domain.Transfer, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+transferColumns+` FROM transfers ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("postgres: list all transfers: %w", err)
	}
	defer rows.Close()

	transfers := make([]domain.Transfer, 0)
	for rows.Next() {
		transfer, err := scanTransfer(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres: scan transfer for reindex: %w", err)
		}
		transfers = append(transfers, transfer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate transfers for reindex: %w", err)
	}
	return transfers, nil
}

func transactionWhere(filters application.TransactionFilters, accountID *int64) (string, []any) {
	conditions := make([]string, 0, 7)
	args := make([]any, 0, 7)
	add := func(template string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(template, len(args)))
	}

	if accountID != nil {
		args = append(args, *accountID)
		placeholder := len(args)
		conditions = append(conditions, fmt.Sprintf(
			"(source_account_id = $%d OR destination_account_id = $%d)", placeholder, placeholder,
		))
	}
	if filters.From != nil {
		add("created_at >= $%d", *filters.From)
	}
	if filters.To != nil {
		add("created_at < $%d", *filters.To)
	}
	if filters.Status != nil {
		add("status = $%d", *filters.Status)
	}
	if filters.MinAmount != nil {
		add("amount_minor >= $%d", *filters.MinAmount)
	}
	if filters.MaxAmount != nil {
		add("amount_minor <= $%d", *filters.MaxAmount)
	}
	if len(conditions) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conditions, " AND "), args
}
