package http

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/security"
)

type transferExecutorStub struct {
	transfer domain.Transfer
	err      error
}

func (s transferExecutorStub) Execute(context.Context, application.TransferCommand) (domain.Transfer, error) {
	return s.transfer, s.err
}

func newTransferTestApp(t *testing.T, executor transferExecutorStub) (*fiber.App, *security.JWTManager) {
	t.Helper()
	log, _ := testLogger()
	tokens, err := security.NewJWTManager("transfer-test-secret-that-is-at-least-32-bytes", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}
	app := NewRouter(log)
	RegisterTransferRoutes(app, TransferDeps{
		Tokens:    tokens,
		Transfers: application.NewTransferUseCase(executor, stubDashboardCache{}),
	})
	return app, tokens
}

func transferRequestBody() fiber.Map {
	return fiber.Map{"beneficiary_id": 1, "amount_minor": 1000, "currency_code": "USD"}
}

func TestCreateTransferEndpoint(t *testing.T) {
	transfer := domain.Transfer{
		ID: "transfer-1", SourceAccountID: 1, DestinationAccountID: 2,
		BeneficiaryName: "Bob Customer", Amount: domain.Money{AmountMinor: 1000, Currency: "USD"},
		ReferenceNumber: "TRF-1", Status: domain.TransferCompleted, CreatedAt: time.Now(),
	}
	app, tokens := newTransferTestApp(t, transferExecutorStub{transfer: transfer})
	token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})

	req := newAuthRequest(t, http.MethodPost, "/api/v1/transfers", transferRequestBody(), token)
	req.Header.Set("Idempotency-Key", "key-1")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want 201", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	if body["id"] != "transfer-1" || body["direction"] != "debit" {
		t.Errorf("body = %v, want transfer-1 debit", body)
	}
}

func TestCreateTransferErrors(t *testing.T) {
	tests := []struct {
		name       string
		executor   transferExecutorStub
		body       any
		key        string
		wantStatus int
	}{
		{"missing key", transferExecutorStub{}, transferRequestBody(), "", http.StatusBadRequest},
		{"invalid amount", transferExecutorStub{err: domain.ErrInvalidAmount}, transferRequestBody(), "key", http.StatusUnprocessableEntity},
		{"insufficient funds", transferExecutorStub{err: domain.ErrInsufficientFunds}, transferRequestBody(), "key", http.StatusUnprocessableEntity},
		{"idempotency conflict", transferExecutorStub{err: domain.ErrIdempotencyConflict}, transferRequestBody(), "key", http.StatusConflict},
		{"missing beneficiary", transferExecutorStub{err: domain.ErrBeneficiaryMissing}, transferRequestBody(), "key", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, tokens := newTransferTestApp(t, tt.executor)
			token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
			req := newAuthRequest(t, http.MethodPost, "/api/v1/transfers", tt.body, token)
			req.Header.Set("Idempotency-Key", tt.key)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request: %v", err)
			}
			resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestCreateTransferRejectsStaff(t *testing.T) {
	app, tokens := newTransferTestApp(t, transferExecutorStub{})
	token, _ := tokens.Issue(domain.User{ID: 1, Role: domain.RoleStaff})
	req := newAuthRequest(t, http.MethodPost, "/api/v1/transfers", transferRequestBody(), token)
	req.Header.Set("Idempotency-Key", "key")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want 403", resp.StatusCode)
	}
}
