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

type transactionRepositoryStub struct {
	items []domain.Transfer
	total int
}

func (s transactionRepositoryStub) List(context.Context, application.TransactionFilters, *int64) ([]domain.Transfer, int, error) {
	return s.items, s.total, nil
}

type reviewRepositoryStub struct {
	transfer domain.Transfer
	err      error
}

func (s reviewRepositoryStub) Review(context.Context, int64, string, domain.ReviewAction) (domain.Transfer, error) {
	return s.transfer, s.err
}

type transactionSearchStub struct {
	err error
}

func (s transactionSearchStub) Search(context.Context, int64, string, int, int) ([]domain.Transfer, int, error) {
	if s.err != nil {
		return nil, 0, s.err
	}
	return []domain.Transfer{{ID: "transfer-1", SourceAccountID: 1, DestinationAccountID: 2, Amount: domain.Money{AmountMinor: 1000, Currency: "USD"}}}, 1, nil
}

func newTransactionTestApp(t *testing.T, reviews reviewRepositoryStub, searches ...application.TransactionSearch) (*fiber.App, *security.JWTManager) {
	t.Helper()
	log, _ := testLogger()
	tokens, err := security.NewJWTManager("history-test-secret-that-is-at-least-32-bytes", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}
	accounts := accountRepositoryStub{byUser: domain.Account{ID: 1, UserID: 2, Number: "1000000001"}}
	transactions := transactionRepositoryStub{
		items: []domain.Transfer{{ID: "transfer-1", SourceAccountID: 1, DestinationAccountID: 2, Amount: domain.Money{AmountMinor: 1000, Currency: "USD"}}},
		total: 8,
	}
	var search application.TransactionSearch
	if len(searches) > 0 {
		search = searches[0]
	}
	app := NewRouter(log)
	RegisterAccountRoutes(app, AccountDeps{
		Tokens:        tokens,
		Dashboard:     application.NewDashboardUseCase(accounts, stubDashboardCache{}),
		Beneficiaries: application.NewBeneficiaryUseCase(beneficiaryRepositoryStub{}, accounts),
	})
	RegisterTransactionRoutes(app, TransactionDeps{
		Tokens:  tokens,
		History: application.NewHistoryUseCase(transactions, accounts, search),
		Reviews: application.NewReviewUseCase(reviews),
	})
	return app, tokens
}

func TestCustomerHistoryEndpoint(t *testing.T) {
	app, tokens := newTransactionTestApp(t, reviewRepositoryStub{})
	token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
	resp := authRequest(t, app, http.MethodGet, "/api/v1/transactions?page=1&page_size=5", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	if body["total"] != float64(8) || body["page_size"] != float64(5) {
		t.Errorf("body = %v, want total 8 page_size 5", body)
	}
	items := body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["direction"] != "debit" {
		t.Errorf("items = %v, want one debit", items)
	}
}

func TestCustomerSearchEndpoint(t *testing.T) {
	app, tokens := newTransactionTestApp(t, reviewRepositoryStub{}, transactionSearchStub{})
	token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
	resp := authRequest(t, app, http.MethodGet, "/api/v1/transactions?q=Bob", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	if body["total"] != float64(1) {
		t.Errorf("body = %v, want one search hit", body)
	}
}

func TestCustomerSearchFailure(t *testing.T) {
	app, tokens := newTransactionTestApp(t, reviewRepositoryStub{}, transactionSearchStub{err: domain.ErrSearchUnavailable})
	token, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
	resp := authRequest(t, app, http.MethodGet, "/api/v1/transactions?q=Bob", nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", resp.StatusCode)
	}
}

func TestStaffHistoryAndReviewEndpoints(t *testing.T) {
	app, tokens := newTransactionTestApp(t, reviewRepositoryStub{transfer: domain.Transfer{ID: "transfer-1", ReviewStatus: domain.ReviewFlagged}})
	token, _ := tokens.Issue(domain.User{ID: 1, Role: domain.RoleStaff})

	resp := authRequest(t, app, http.MethodGet, "/api/v1/staff/transactions?status=completed&min_amount=100&page_size=10", nil, token)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("history status = %d, want 200", resp.StatusCode)
	}

	resp = authRequest(t, app, http.MethodPatch, "/api/v1/staff/transactions/00000000-0000-0000-0000-000000000001/review", fiber.Map{"action": "flag"}, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("review status = %d, want 200", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	if body["review_status"] != "flagged" {
		t.Errorf("review body = %v, want flagged", body)
	}
}

func TestReviewRejectsInvalidTransitionAndCustomer(t *testing.T) {
	app, tokens := newTransactionTestApp(t, reviewRepositoryStub{err: domain.ErrInvalidReviewTransition})
	staffToken, _ := tokens.Issue(domain.User{ID: 1, Role: domain.RoleStaff})
	resp := authRequest(t, app, http.MethodPatch, "/api/v1/staff/transactions/00000000-0000-0000-0000-000000000001/review", fiber.Map{"action": "flag"}, staffToken)
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("transition status = %d, want 409", resp.StatusCode)
	}

	customerToken, _ := tokens.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
	resp = authRequest(t, app, http.MethodGet, "/api/v1/staff/transactions", nil, customerToken)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("customer staff-history status = %d, want 403", resp.StatusCode)
	}
}
