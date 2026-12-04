package postgres

import "github.com/parakram/aurixpay-lite/backend/internal/core/domain"

const transferColumns = `id, idempotency_key, request_fingerprint, source_account_id, destination_account_id,
	beneficiary_name, amount_minor, currency_code, reference_number,
	status, review_status, reviewed_by, reviewed_at, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTransfer(row rowScanner) (domain.Transfer, error) {
	var transfer domain.Transfer
	var amountMinor int64
	if err := row.Scan(
		&transfer.ID, &transfer.IdempotencyKey, &transfer.RequestFingerprint,
		&transfer.SourceAccountID, &transfer.DestinationAccountID, &transfer.BeneficiaryName,
		&amountMinor, &transfer.Amount.Currency, &transfer.ReferenceNumber,
		&transfer.Status, &transfer.ReviewStatus, &transfer.ReviewedBy, &transfer.ReviewedAt,
		&transfer.CreatedAt, &transfer.UpdatedAt,
	); err != nil {
		return domain.Transfer{}, err
	}
	transfer.Amount.AmountMinor = amountMinor
	return transfer, nil
}
