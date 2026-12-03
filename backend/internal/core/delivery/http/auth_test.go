package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
	"github.com/parakram/aurixpay-lite/backend/internal/platform/security"
)

const authTestPasswordHash = "$2a$10$5UjJ07Y5xObBV8m0elYUmuYDu8Aj7eMTFnOdMnjnZM8NGB5uCcY.i"

type stubUserRepository struct{}

func (stubUserRepository) FindByEmail(context.Context, string) (domain.User, error) {
	return domain.User{ID: 2, Email: "alice@aurix.test", PasswordHash: authTestPasswordHash, Role: domain.RoleCustomer}, nil
}

func newAuthTestApp(t *testing.T, allow LoginRateLimitFunc) (*fiber.App, *security.JWTManager) {
	t.Helper()
	log, _ := testLogger()
	tokens, err := security.NewJWTManager("auth-test-secret-that-is-at-least-32-bytes", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}
	app := NewRouter(log)
	RegisterAuthRoutes(app, log, AuthDeps{
		Login:      application.NewLoginUseCase(stubUserRepository{}, tokens),
		Tokens:     tokens,
		AllowLogin: allow,
	})
	return app, tokens
}

func newAuthRequest(t *testing.T, method, path string, body any, token string) *http.Request {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func authRequest(t *testing.T, app *fiber.App, method, path string, body any, token string) *http.Response {
	t.Helper()
	resp, err := app.Test(newAuthRequest(t, method, path, body, token))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func decodeAuthBody(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body
}

func loginToken(t *testing.T, app *fiber.App) string {
	t.Helper()
	resp := authRequest(t, app, http.MethodPost, "/api/v1/auth/login", fiber.Map{"email": "alice@aurix.test", "password": "password123"}, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d, want 200", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	token, _ := body["token"].(string)
	if token == "" {
		t.Fatal("login returned no token")
	}
	return token
}

func TestLoginAndMe(t *testing.T) {
	app, _ := newAuthTestApp(t, func(context.Context, string) (bool, error) { return true, nil })
	token := loginToken(t, app)

	resp := authRequest(t, app, http.MethodGet, "/api/v1/auth/me", nil, token)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d, want 200", resp.StatusCode)
	}
	body := decodeAuthBody(t, resp)
	if body["user_id"] != float64(2) || body["role"] != "customer" {
		t.Errorf("identity = %v, want user 2 customer", body)
	}
}

func TestLoginFailures(t *testing.T) {
	app, _ := newAuthTestApp(t, func(context.Context, string) (bool, error) { return true, nil })

	tests := []struct {
		name       string
		body       any
		wantStatus int
	}{
		{"wrong password", fiber.Map{"email": "alice@aurix.test", "password": "wrong"}, http.StatusUnauthorized},
		{"missing password", fiber.Map{"email": "alice@aurix.test"}, http.StatusBadRequest},
		{"malformed json", "{not-json", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := authRequest(t, app, http.MethodPost, "/api/v1/auth/login", tt.body, "")
			defer resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestMeRequiresToken(t *testing.T) {
	app, _ := newAuthTestApp(t, func(context.Context, string) (bool, error) { return true, nil })
	resp := authRequest(t, app, http.MethodGet, "/api/v1/auth/me", nil, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}

func TestRoleAuthorization(t *testing.T) {
	app, tokens := newAuthTestApp(t, func(context.Context, string) (bool, error) { return true, nil })
	app.Get("/staff-only", Authenticate(tokens), RequireRole(domain.RoleStaff), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	customerToken := loginToken(t, app)
	resp := authRequest(t, app, http.MethodGet, "/staff-only", nil, customerToken)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("customer status = %d, want 403", resp.StatusCode)
	}

	staffToken, err := tokens.Issue(domain.User{ID: 1, Role: domain.RoleStaff})
	if err != nil {
		t.Fatalf("issue staff token: %v", err)
	}
	resp = authRequest(t, app, http.MethodGet, "/staff-only", nil, staffToken)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("staff status = %d, want 204", resp.StatusCode)
	}
}

func TestLoginRateLimit(t *testing.T) {
	limited, _ := newAuthTestApp(t, func(context.Context, string) (bool, error) { return false, nil })
	resp := authRequest(t, limited, http.MethodPost, "/api/v1/auth/login", fiber.Map{"email": "alice@aurix.test", "password": "password123"}, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("limited status = %d, want 429", resp.StatusCode)
	}

	degraded, _ := newAuthTestApp(t, func(context.Context, string) (bool, error) { return false, errors.New("redis down") })
	if token := loginToken(t, degraded); token == "" {
		t.Error("login should continue when rate limiting is unavailable")
	}
}
