package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type BeneficiaryRepository struct {
	db *sql.DB
}

func NewBeneficiaryRepository(db *sql.DB) *BeneficiaryRepository {
	return &BeneficiaryRepository{db: db}
}

func (r *BeneficiaryRepository) ListActive(ctx context.Context, ownerUserID int64) ([]domain.Beneficiary, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, owner_user_id, name, account_number, created_at, deleted_at
		 FROM beneficiaries
		 WHERE owner_user_id = $1 AND deleted_at IS NULL
		 ORDER BY created_at DESC, id DESC`,
		ownerUserID,
	)
	if err != nil {
		return nil, fmt.Errorf("postgres: list beneficiaries: %w", err)
	}
	defer rows.Close()

	beneficiaries := make([]domain.Beneficiary, 0)
	for rows.Next() {
		var beneficiary domain.Beneficiary
		if err := rows.Scan(
			&beneficiary.ID, &beneficiary.OwnerUserID, &beneficiary.Name,
			&beneficiary.AccountNumber, &beneficiary.CreatedAt, &beneficiary.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres: scan beneficiary: %w", err)
		}
		beneficiaries = append(beneficiaries, beneficiary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate beneficiaries: %w", err)
	}
	return beneficiaries, nil
}

func (r *BeneficiaryRepository) Create(ctx context.Context, beneficiary domain.Beneficiary) (domain.Beneficiary, error) {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO beneficiaries (owner_user_id, name, account_number)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at`,
		beneficiary.OwnerUserID, beneficiary.Name, beneficiary.AccountNumber,
	).Scan(&beneficiary.ID, &beneficiary.CreatedAt)
	if isUniqueViolation(err) {
		return domain.Beneficiary{}, domain.ErrDuplicateBeneficiary
	}
	if err != nil {
		return domain.Beneficiary{}, fmt.Errorf("postgres: create beneficiary: %w", err)
	}
	return beneficiary, nil
}

func (r *BeneficiaryRepository) SoftDelete(ctx context.Context, ownerUserID, beneficiaryID int64) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE beneficiaries SET deleted_at = now()
		 WHERE id = $1 AND owner_user_id = $2 AND deleted_at IS NULL`,
		beneficiaryID, ownerUserID,
	)
	if err != nil {
		return fmt.Errorf("postgres: delete beneficiary: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres: deleted beneficiary rows: %w", err)
	}
	if affected == 0 {
		return domain.ErrBeneficiaryMissing
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
