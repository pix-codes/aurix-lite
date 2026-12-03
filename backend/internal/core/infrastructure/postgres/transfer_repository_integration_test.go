//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/database"
)

func resetTransferTestDB(t *testing.T) (*sql.DB, *TransferRepository) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := database.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`DROP TABLE IF EXISTS outbox, transfers, beneficiaries, accounts, users CASCADE;
		DROP TABLE IF EXISTS schema_migrations;`); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	if err := database.Migrate(dsn); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return db, NewTransferRepository(db)
}

func testCommand(key, fingerprint string, amount int64) application.TransferCommand {
	return application.TransferCommand{
		SourceUserID:       2,
		BeneficiaryID:      1,
		IdempotencyKey:     key,
		Amount:             domain.Money{AmountMinor: amount, Currency: domain.CurrencyUSD},
		RequestFingerprint: fingerprint,
	}
}

func accountBalance(t *testing.T, db *sql.DB, accountID int64) int64 {
	t.Helper()
	var balance int64
	if err := db.QueryRow(`SELECT balance_minor FROM accounts WHERE id = $1`, accountID).Scan(&balance); err != nil {
		t.Fatalf("balance for account %d: %v", accountID, err)
	}
	return balance
}

func rowCount(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var count int
	if err := db.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("count query: %v", err)
	}
	return count
}

func TestIntegrationTransferSuccess(t *testing.T) {
	db, repository := resetTransferTestDB(t)
	transfer, err := repository.Execute(context.Background(), testCommand("success-1", "fp-success", 1000))
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if transfer.Status != domain.TransferCompleted || transfer.ReferenceNumber == "" {
		t.Errorf("transfer = %+v, want completed with reference", transfer)
	}
	if accountBalance(t, db, 1) != 99000 || accountBalance(t, db, 2) != 101000 {
		t.Errorf("balances = %d/%d, want 99000/101000", accountBalance(t, db, 1), accountBalance(t, db, 2))
	}
	if rowCount(t, db, `SELECT count(*) FROM outbox`) != 1 {
		t.Error("expected one outbox event")
	}
}

func TestIntegrationIdempotentReplay(t *testing.T) {
	db, repository := resetTransferTestDB(t)
	command := testCommand("replay-1", "fp-replay", 1000)
	first, err := repository.Execute(context.Background(), command)
	if err != nil {
		t.Fatalf("first Execute: %v", err)
	}
	second, err := repository.Execute(context.Background(), command)
	if err != nil {
		t.Fatalf("second Execute: %v", err)
	}
	if first.ID != second.ID {
		t.Errorf("IDs = %s/%s, want same transfer", first.ID, second.ID)
	}
	if accountBalance(t, db, 1) != 99000 || accountBalance(t, db, 2) != 101000 {
		t.Error("idempotent replay moved money twice")
	}
	if rowCount(t, db, `SELECT count(*) FROM transfers WHERE idempotency_key = $1`, command.IdempotencyKey) != 1 {
		t.Error("idempotent replay created a second transfer")
	}
}

func TestIntegrationIdempotencyConflict(t *testing.T) {
	db, repository := resetTransferTestDB(t)
	if _, err := repository.Execute(context.Background(), testCommand("conflict-1", "fp-a", 1000)); err != nil {
		t.Fatalf("first Execute: %v", err)
	}
	_, err := repository.Execute(context.Background(), testCommand("conflict-1", "fp-b", 2000))
	if !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Errorf("error = %v, want ErrIdempotencyConflict", err)
	}
	if accountBalance(t, db, 1) != 99000 || accountBalance(t, db, 2) != 101000 {
		t.Error("conflicting request changed balances")
	}
}

func TestIntegrationConcurrentSameIdempotencyKey(t *testing.T) {
	db, repository := resetTransferTestDB(t)
	command := testCommand("concurrent-key", "fp-concurrent", 1000)
	start := make(chan struct{})
	results := make([]domain.Transfer, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			results[index], errs[index] = repository.Execute(context.Background(), command)
		}(i)
	}
	close(start)
	wg.Wait()
	for i := range errs {
		if errs[i] != nil {
			t.Fatalf("concurrent Execute %d: %v", i, errs[i])
		}
	}
	if results[0].ID != results[1].ID {
		t.Errorf("IDs = %s/%s, want one shared transfer", results[0].ID, results[1].ID)
	}
	if accountBalance(t, db, 1) != 99000 || accountBalance(t, db, 2) != 101000 {
		t.Error("concurrent same-key requests debited more than once")
	}
	if rowCount(t, db, `SELECT count(*) FROM transfers WHERE idempotency_key = $1`, command.IdempotencyKey) != 1 {
		t.Error("concurrent same-key requests created multiple transfers")
	}
}

func TestIntegrationConcurrentFullBalanceTransfers(t *testing.T) {
	db, repository := resetTransferTestDB(t)
	start := make(chan struct{})
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			_, errs[index] = repository.Execute(context.Background(), testCommand(
				"full-balance-"+string(rune('a'+index)),
				"fp-full-"+string(rune('a'+index)),
				100000,
			))
		}(i)
	}
	close(start)
	wg.Wait()

	var succeeded, insufficient int
	for _, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, domain.ErrInsufficientFunds):
			insufficient++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 || insufficient != 1 {
		t.Errorf("succeeded = %d insufficient = %d, want exactly one of each", succeeded, insufficient)
	}
	if accountBalance(t, db, 1) != 0 || accountBalance(t, db, 2) != 200000 {
		t.Errorf("balances = %d/%d, want 0/200000 with total conserved", accountBalance(t, db, 1), accountBalance(t, db, 2))
	}
}

func TestIntegrationRollbackOnOutboxFailure(t *testing.T) {
	db, repository := resetTransferTestDB(t)
	if _, err := db.Exec(`CREATE FUNCTION reject_outbox() RETURNS trigger AS $$
		BEGIN RAISE EXCEPTION 'forced outbox failure'; END;
		$$ LANGUAGE plpgsql;
		CREATE TRIGGER reject_outbox_insert BEFORE INSERT ON outbox
		FOR EACH ROW EXECUTE FUNCTION reject_outbox();`); err != nil {
		t.Fatalf("create failure trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(`DROP TRIGGER IF EXISTS reject_outbox_insert ON outbox;
			DROP FUNCTION IF EXISTS reject_outbox();`)
	})

	_, err := repository.Execute(context.Background(), testCommand("rollback-1", "fp-rollback", 1000))
	if err == nil {
		t.Fatal("expected forced outbox failure")
	}
	if accountBalance(t, db, 1) != 100000 || accountBalance(t, db, 2) != 100000 {
		t.Error("outbox failure left a partial balance update")
	}
	if rowCount(t, db, `SELECT count(*) FROM transfers WHERE idempotency_key = $1`, "rollback-1") != 0 {
		t.Error("outbox failure left a committed transfer")
	}
}

func TestIntegrationBeneficiaryOwnershipAndSelfTransfer(t *testing.T) {
	db, repository := resetTransferTestDB(t)
	_, err := repository.Execute(context.Background(), application.TransferCommand{
		SourceUserID: 3, BeneficiaryID: 1, IdempotencyKey: "not-owner",
		Amount: domain.Money{AmountMinor: 1000, Currency: domain.CurrencyUSD}, RequestFingerprint: "fp-owner",
	})
	if !errors.Is(err, domain.ErrBeneficiaryMissing) {
		t.Errorf("error = %v, want ErrBeneficiaryMissing", err)
	}

	if _, err := db.Exec(`INSERT INTO beneficiaries (owner_user_id, name, account_number)
		VALUES (2, 'Self', '1000000001')`); err != nil {
		t.Fatalf("insert self beneficiary: %v", err)
	}
	_, err = repository.Execute(context.Background(), application.TransferCommand{
		SourceUserID: 2, BeneficiaryID: 3, IdempotencyKey: "self",
		Amount: domain.Money{AmountMinor: 1000, Currency: domain.CurrencyUSD}, RequestFingerprint: "fp-self",
	})
	if !errors.Is(err, domain.ErrSelfTransfer) {
		t.Errorf("error = %v, want ErrSelfTransfer", err)
	}
}
