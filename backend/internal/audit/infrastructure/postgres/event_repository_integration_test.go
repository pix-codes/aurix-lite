//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/audit/application"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/database"
)

func resetAuditTestDB(t *testing.T) (*sql.DB, *EventRepository) {
	t.Helper()
	dsn := os.Getenv("TEST_AUDIT_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_AUDIT_DATABASE_URL is not set")
	}
	db, err := database.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect audit test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`DROP TABLE IF EXISTS notifications, audit_log CASCADE;
		DROP TABLE IF EXISTS schema_migrations;`); err != nil {
		t.Fatalf("reset audit schema: %v", err)
	}
	if err := database.MigrateAudit(dsn); err != nil {
		t.Fatalf("migrate audit database: %v", err)
	}
	return db, NewEventRepository(db)
}

func auditRowCount(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var count int
	if err := db.QueryRow(query).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	return count
}

func TestIntegrationDuplicateEventConsumption(t *testing.T) {
	db, repository := resetAuditTestDB(t)
	event := application.Event{
		ID:   "11111111-1111-1111-1111-111111111111",
		Type: "transfer.completed.v1",
		Payload: []byte(`{"version":1,"transfer_id":"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			"destination_user_id":3,"amount_minor":1000,"currency":"USD","reference_number":"TRF-TEST"}`),
	}

	first, err := repository.Record(context.Background(), event)
	if err != nil {
		t.Fatalf("first Record: %v", err)
	}
	second, err := repository.Record(context.Background(), event)
	if err != nil {
		t.Fatalf("second Record: %v", err)
	}
	if !first || second {
		t.Errorf("new/duplicate = %v/%v, want true/false", first, second)
	}
	if auditRowCount(t, db, `SELECT count(*) FROM audit_log`) != 1 {
		t.Error("duplicate event created a second audit row")
	}
	if auditRowCount(t, db, `SELECT count(*) FROM notifications`) != 1 {
		t.Error("duplicate event created a second notification")
	}
	var message string
	if err := db.QueryRow(`SELECT message FROM notifications`).Scan(&message); err != nil {
		t.Fatalf("read notification: %v", err)
	}
	if message != "You received 10.00 USD (reference TRF-TEST)" {
		t.Errorf("message = %q, want formatted minor units", message)
	}
}

func TestIntegrationOldTransferEventIsAuditOnly(t *testing.T) {
	db, repository := resetAuditTestDB(t)
	event := application.Event{
		ID:      "44444444-4444-4444-4444-444444444444",
		Type:    "transfer.completed.v1",
		Payload: []byte(`{"version":1,"transfer_id":"cccccccc-cccc-cccc-cccc-cccccccccccc","amount_minor":1000,"currency":"USD"}`),
	}
	if newEvent, err := repository.Record(context.Background(), event); err != nil || !newEvent {
		t.Fatalf("old event Record = %v/%v", newEvent, err)
	}
	if auditRowCount(t, db, `SELECT count(*) FROM audit_log`) != 1 {
		t.Error("old event was not audited")
	}
	if auditRowCount(t, db, `SELECT count(*) FROM notifications`) != 0 {
		t.Error("old event without destination user should not create a notification")
	}
}

func TestIntegrationReviewAndUnknownEvents(t *testing.T) {
	db, repository := resetAuditTestDB(t)
	review := application.Event{
		ID:      "22222222-2222-2222-2222-222222222222",
		Type:    "transfer.reviewed.v1",
		Payload: []byte(`{"version":1,"transfer_id":"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"}`),
	}
	if newEvent, err := repository.Record(context.Background(), review); err != nil || !newEvent {
		t.Fatalf("review Record = %v/%v", newEvent, err)
	}
	unknown := application.Event{
		ID:      "33333333-3333-3333-3333-333333333333",
		Type:    "future.event.v1",
		Payload: []byte(`{}`),
	}
	if newEvent, err := repository.Record(context.Background(), unknown); err != nil || !newEvent {
		t.Fatalf("unknown Record = %v/%v", newEvent, err)
	}
	if auditRowCount(t, db, `SELECT count(*) FROM audit_log`) != 2 {
		t.Error("expected two audit rows")
	}
	if auditRowCount(t, db, `SELECT count(*) FROM notifications`) != 0 {
		t.Error("review and unknown events should not create notifications")
	}
}
