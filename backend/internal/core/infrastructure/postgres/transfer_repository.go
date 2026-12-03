package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type TransferRepository struct {
	db *sql.DB
}

func NewTransferRepository(db *sql.DB) *TransferRepository {
	return &TransferRepository{db: db}
}

type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type transferCompletedEvent struct {
	Version              int       `json:"version"`
	TransferID           string    `json:"transfer_id"`
	SourceAccountID      int64     `json:"source_account_id"`
	DestinationAccountID int64     `json:"destination_account_id"`
	AmountMinor          int64     `json:"amount_minor"`
	Currency             string    `json:"currency"`
	BeneficiaryName      string    `json:"beneficiary_name"`
	ReferenceNumber      string    `json:"reference_number"`
	CreatedAt            time.Time `json:"created_at"`
}

func (r *TransferRepository) Execute(ctx context.Context, command application.TransferCommand) (domain.Transfer, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Transfer{}, transferError("begin transfer", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	source, err := findAccountByUser(ctx, tx, command.SourceUserID)
	if err != nil {
		return domain.Transfer{}, err
	}
	beneficiaryName, destinationNumber, err := findBeneficiaryTarget(ctx, tx, command.SourceUserID, command.BeneficiaryID)
	if err != nil {
		return domain.Transfer{}, err
	}
	destination, err := findAccountByNumber(ctx, tx, destinationNumber)
	if err != nil {
		return domain.Transfer{}, err
	}
	if source.ID == destination.ID {
		return domain.Transfer{}, domain.ErrSelfTransfer
	}

	firstID, secondID := source.ID, destination.ID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}
	first, err := lockAccount(ctx, tx, firstID)
	if err != nil {
		return domain.Transfer{}, err
	}
	second, err := lockAccount(ctx, tx, secondID)
	if err != nil {
		return domain.Transfer{}, err
	}
	lockedSource, lockedDestination := first, second
	if source.ID != firstID {
		lockedSource, lockedDestination = second, first
	}

	existing, found, err := findByIdempotency(ctx, tx, lockedSource.ID, command.IdempotencyKey)
	if err != nil {
		return domain.Transfer{}, err
	}
	if found {
		if existing.RequestFingerprint != command.RequestFingerprint {
			return domain.Transfer{}, domain.ErrIdempotencyConflict
		}
		return existing, nil
	}

	amount := command.Amount.AmountMinor
	if lockedSource.Currency != command.Amount.Currency || lockedDestination.Currency != command.Amount.Currency {
		return domain.Transfer{}, domain.ErrCurrencyMismatch
	}
	if lockedSource.BalanceMinor < amount {
		return domain.Transfer{}, domain.ErrInsufficientFunds
	}
	if lockedDestination.BalanceMinor > math.MaxInt64-amount {
		return domain.Transfer{}, domain.ErrBalanceOverflow
	}

	result, err := tx.ExecContext(ctx,
		`UPDATE accounts SET balance_minor = balance_minor - $1, updated_at = now()
		 WHERE id = $2 AND balance_minor >= $1`,
		amount, lockedSource.ID,
	)
	if err != nil {
		return domain.Transfer{}, transferError("debit source", err)
	}
	debited, err := result.RowsAffected()
	if err != nil {
		return domain.Transfer{}, transferError("debit rows", err)
	}
	if debited != 1 {
		return domain.Transfer{}, domain.ErrInsufficientFunds
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE accounts SET balance_minor = balance_minor + $1, updated_at = now() WHERE id = $2`,
		amount, lockedDestination.ID,
	); err != nil {
		return domain.Transfer{}, transferError("credit destination", err)
	}

	now := time.Now().UTC()
	transfer := domain.Transfer{
		ID:                   uuid.NewString(),
		IdempotencyKey:       command.IdempotencyKey,
		RequestFingerprint:   command.RequestFingerprint,
		SourceAccountID:      lockedSource.ID,
		DestinationAccountID: lockedDestination.ID,
		BeneficiaryName:      beneficiaryName,
		Amount:               command.Amount,
		ReferenceNumber:      transferReference(uuid.NewString()),
		Status:               domain.TransferCompleted,
		ReviewStatus:         domain.ReviewNone,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO transfers (
			id, idempotency_key, request_fingerprint, source_account_id, destination_account_id,
			beneficiary_name, amount_minor, currency_code, reference_number,
			status, review_status, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		transfer.ID, transfer.IdempotencyKey, transfer.RequestFingerprint,
		transfer.SourceAccountID, transfer.DestinationAccountID, transfer.BeneficiaryName,
		transfer.Amount.AmountMinor, transfer.Amount.Currency, transfer.ReferenceNumber,
		transfer.Status, transfer.ReviewStatus, transfer.CreatedAt, transfer.UpdatedAt,
	); err != nil {
		if isIdempotencyViolation(err) {
			_ = tx.Rollback()
			return r.resolveConcurrentIdempotency(ctx, lockedSource.ID, command)
		}
		return domain.Transfer{}, transferError("insert transfer", err)
	}

	payload, err := json.Marshal(transferCompletedEvent{
		Version:              1,
		TransferID:           transfer.ID,
		SourceAccountID:      transfer.SourceAccountID,
		DestinationAccountID: transfer.DestinationAccountID,
		AmountMinor:          transfer.Amount.AmountMinor,
		Currency:             transfer.Amount.Currency,
		BeneficiaryName:      transfer.BeneficiaryName,
		ReferenceNumber:      transfer.ReferenceNumber,
		CreatedAt:            transfer.CreatedAt,
	})
	if err != nil {
		return domain.Transfer{}, fmt.Errorf("postgres: encode outbox event: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO outbox (event_id, aggregate_id, event_type, payload) VALUES ($1, $2, $3, $4)`,
		uuid.NewString(), transfer.ID, "transfer.completed.v1", payload,
	); err != nil {
		return domain.Transfer{}, transferError("insert outbox", err)
	}

	if err := tx.Commit(); err != nil {
		return domain.Transfer{}, transferError("commit transfer", err)
	}
	committed = true
	return transfer, nil
}

func (r *TransferRepository) resolveConcurrentIdempotency(
	ctx context.Context,
	sourceAccountID int64,
	command application.TransferCommand,
) (domain.Transfer, error) {
	existing, found, err := findByIdempotency(ctx, r.db, sourceAccountID, command.IdempotencyKey)
	if err != nil {
		return domain.Transfer{}, err
	}
	if !found {
		return domain.Transfer{}, domain.ErrIdempotencyConflict
	}
	if existing.RequestFingerprint != command.RequestFingerprint {
		return domain.Transfer{}, domain.ErrIdempotencyConflict
	}
	return existing, nil
}

func findAccountByUser(ctx context.Context, tx *sql.Tx, userID int64) (domain.Account, error) {
	var account domain.Account
	err := tx.QueryRowContext(ctx,
		`SELECT id, user_id, account_number, currency_code, balance_minor FROM accounts WHERE user_id = $1`,
		userID,
	).Scan(&account.ID, &account.UserID, &account.Number, &account.Currency, &account.BalanceMinor)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, transferError("find source account", err)
	}
	return account, nil
}

func findAccountByNumber(ctx context.Context, tx *sql.Tx, number string) (domain.Account, error) {
	var account domain.Account
	err := tx.QueryRowContext(ctx,
		`SELECT id, user_id, account_number, currency_code, balance_minor FROM accounts WHERE account_number = $1`,
		number,
	).Scan(&account.ID, &account.UserID, &account.Number, &account.Currency, &account.BalanceMinor)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, transferError("find destination account", err)
	}
	return account, nil
}

func findBeneficiaryTarget(ctx context.Context, tx *sql.Tx, ownerUserID, beneficiaryID int64) (string, string, error) {
	var name, number string
	err := tx.QueryRowContext(ctx,
		`SELECT name, account_number FROM beneficiaries
		 WHERE id = $1 AND owner_user_id = $2 AND deleted_at IS NULL`,
		beneficiaryID, ownerUserID,
	).Scan(&name, &number)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", domain.ErrBeneficiaryMissing
	}
	if err != nil {
		return "", "", transferError("find beneficiary", err)
	}
	return name, number, nil
}

func lockAccount(ctx context.Context, tx *sql.Tx, accountID int64) (domain.Account, error) {
	var account domain.Account
	err := tx.QueryRowContext(ctx,
		`SELECT id, user_id, account_number, currency_code, balance_minor FROM accounts WHERE id = $1 FOR UPDATE`,
		accountID,
	).Scan(&account.ID, &account.UserID, &account.Number, &account.Currency, &account.BalanceMinor)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, transferError("lock account", err)
	}
	return account, nil
}

func findByIdempotency(ctx context.Context, db queryRower, sourceAccountID int64, key string) (domain.Transfer, bool, error) {
	var transfer domain.Transfer
	var amountMinor int64
	err := db.QueryRowContext(ctx,
		`SELECT id, idempotency_key, request_fingerprint, source_account_id, destination_account_id,
		        beneficiary_name, amount_minor, currency_code, reference_number,
		        status, review_status, reviewed_by, created_at, updated_at
		 FROM transfers WHERE source_account_id = $1 AND idempotency_key = $2`,
		sourceAccountID, key,
	).Scan(
		&transfer.ID, &transfer.IdempotencyKey, &transfer.RequestFingerprint,
		&transfer.SourceAccountID, &transfer.DestinationAccountID, &transfer.BeneficiaryName,
		&amountMinor, &transfer.Amount.Currency, &transfer.ReferenceNumber,
		&transfer.Status, &transfer.ReviewStatus, &transfer.ReviewedBy, &transfer.CreatedAt, &transfer.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Transfer{}, false, nil
	}
	if err != nil {
		return domain.Transfer{}, false, transferError("find idempotency record", err)
	}
	transfer.Amount.AmountMinor = amountMinor
	return transfer, true, nil
}

func transferReference(id string) string {
	return "TRF-" + strings.ToUpper(strings.ReplaceAll(id, "-", "")[:12])
}

func isIdempotencyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "transfers_source_account_id_idempotency_key_key"
}

func transferError(stage string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "40P01" || pgErr.Code == "40001") {
		return domain.ErrTransactionConflict
	}
	return fmt.Errorf("postgres: %s: %w", stage, err)
}
