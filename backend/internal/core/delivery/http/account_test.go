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

type accountRepositoryStub struct {
	byUser    domain.Account
	byNumber  domain.Account
	transfers []domain.Transfer
}

func (s accountRepositoryStub) FindByUserID(context.Context, int64) (domain.Account, error) {
	return s.byUser, nil
}

func (s accountRepositoryStub) FindByNumber(context.Context, string) (domain.Account, error) {
	return s.byNumber, nil
}

func (s accountRepositoryStub) ListRecentTransfers(context.Context, int64, int) ([]domain.Transfer, error) {
	return s.transfers, nil
}

type beneficiaryRepositoryStub struct {
	items     []domain.Beneficiary
	createErr error
	deleteErr error
}

func (s beneficiaryRepositoryStub) ListActive(context.Context, int64) ([]domain.Beneficiary, error) {
	return s.items, nil
}

func (s beneficiaryRepositoryStub) Create(_ context.Context, beneficiary domain.Beneficiary) (domain.Beneficiary, error) {
	if s.createErr != nil {
		return domain.Beneficiary{}, s.createErr
	}
	beneficiary.ID = 10
	return beneficiary, nil
}

func (s beneficiaryRepositoryStub) SoftDelete(context.Context, int64, int64) error {
	return s.deleteErr
}

func newAccountTestApp(t *testing.T, beneficiaries beneficiaryRepositoryStub) (*fiber.App, *security.JWTManager) {
	t.Helper()
	log, _ := testLogger()
	tokens, err := security.NewJWTManager("account-test-secret-that-is-at-least-32-bytes", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}
	accounts := accountRepositoryStub{
		byUser:   domain.Account{ID: 1, UserID: 2, Number: "1000000001", Currency: "USD", BalanceMinor: 100000},
		byNumber: domain.Account{ID: 2, UserID: 3, Number: "1000000002", Currency: "USD", BalanceMinor: 100000},
		transfers: []domain.Transfer{
			{ID: "debit", SourceAccountID: 1, DestinationAccountID: 2, Amount: domain.Money{AmountMinor: 500, Currency: "USD"}},
			{ID: "credit", SourceAccountID: 2, DestinationAccountID: 1, Amount: domain.Money{AmountMinor: 700, Currency: "USD"}},
		},
	}
	app := NewRouter(log)
	RegisterAccountRoutes(app, AccountDeps{
		Tokens:        tokens,
		Dashboard:     application.NewDashboardUseCase(accounts, stubDashboardCache{}),
		Beneficiaries: application.NewBeneficiaryUseCase(beneficiaries, accounts),
	})
	return app, tokens
}

type stubDashboardCache struct{}

func (stubDashboardCache) Get(context.Context, int64) (application.Dashboard, bool) {
	return application.Dashboard{}, false
}
func (stubDashboardCache) Set(context.Context, int64, application.Dashboard) error { return nil }
func (stubDashboardCache) Invalidate(context.Context, ...int64) error              { return nil }

func TestDashboardEndpoint(t *testing.T) {
	app, tokens := newAccountTestApp(t, beneficiaryRepositoryStub{})
	token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})

	resp := authRequest(t, app, http.MethodGet, "/api/v1/dashboard", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	account := body["account"].(map[string]any)
	if account["balance_minor"] != float64(100000) {
		t.Errorf("balance = %v, want 100000", account["balance_minor"])
	}
	transactions := body["recent_transactions"].([]any)
	if len(transactions) != 2 {
		t.Fatalf("transactions = %d, want 2", len(transactions))
	}
	if transactions[0].(map[string]any)["direction"] != "debit" || transactions[1].(map[string]any)["direction"] != "credit" {
		t.Errorf("directions = %v, want debit then credit", transactions)
	}
}

func TestDashboardRejectsStaff(t *testing.T) {
	app, tokens := newAccountTestApp(t, beneficiaryRepositoryStub{})
	token, _ := tokens.Issue(domain.User{ID: 1, Role: domain.RoleStaff})
	resp := authRequest(t, app, http.MethodGet, "/api/v1/dashboard", nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want 403", resp.StatusCode)
	}
}

func TestBeneficiaryEndpoints(t *testing.T) {
	app, tokens := newAccountTestApp(t, beneficiaryRepositoryStub{items: []domain.Beneficiary{{ID: 1, Name: "Bob Customer", AccountNumber: "1000000002"}}})
	token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})

	resp := authRequest(t, app, http.MethodGet, "/api/v1/beneficiaries", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want 200", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	if len(body["items"].([]any)) != 1 {
		t.Errorf("items = %v, want one beneficiary", body["items"])
	}

	resp = authRequest(t, app, http.MethodPost, "/api/v1/beneficiaries", fiber.Map{"name": "Bob Customer", "account_number": "1000000002"}, token)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add status = %d, want 201", resp.StatusCode)
	}
	body = decodeAuthBody(t, resp)
	if body["id"] != float64(10) {
		t.Errorf("created id = %v, want 10", body["id"])
	}

	resp = authRequest(t, app, http.MethodDelete, "/api/v1/beneficiaries/1", nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("delete status = %d, want 204", resp.StatusCode)
	}
}

func TestBeneficiaryDeleteValidation(t *testing.T) {
	app, tokens := newAccountTestApp(t, beneficiaryRepositoryStub{deleteErr: domain.ErrBeneficiaryMissing})
	token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})

	resp := authRequest(t, app, http.MethodDelete, "/api/v1/beneficiaries/not-a-number", nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("invalid id status = %d, want 400", resp.StatusCode)
	}
	resp = authRequest(t, app, http.MethodDelete, "/api/v1/beneficiaries/99", nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing id status = %d, want 404", resp.StatusCode)
	}
}
