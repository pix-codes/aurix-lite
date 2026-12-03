package security

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

const testSecret = "test-secret-that-is-at-least-32-bytes-long"

func TestJWTIssueAndValidate(t *testing.T) {
	manager, err := NewJWTManager(testSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager: %v", err)
	}
	token, err := manager.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	identity, err := manager.Validate(token)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if identity.UserID != 2 || identity.Role != domain.RoleCustomer {
		t.Errorf("identity = %+v, want user 2 customer", identity)
	}
}

func TestJWTRejectsInvalidTokens(t *testing.T) {
	manager, _ := NewJWTManager(testSecret, 15*time.Minute)
	otherManager, _ := NewJWTManager("another-secret-that-is-at-least-32-bytes", 15*time.Minute)

	validToken, _ := manager.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, authClaims{
		Role: string(domain.RoleCustomer),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "2",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{"malformed", "not-a-jwt"},
		{"wrong signature", validToken[:len(validToken)-2] + "xx"},
		{"signed with another secret", mustIssue(t, otherManager)},
		{"expired", expiredToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := manager.Validate(tt.token); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("error = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestNewJWTManagerValidation(t *testing.T) {
	if _, err := NewJWTManager("short", time.Minute); err == nil {
		t.Error("expected weak-secret error")
	}
	if _, err := NewJWTManager(testSecret, 0); err == nil {
		t.Error("expected non-positive-TTL error")
	}
}

func mustIssue(t *testing.T, manager *JWTManager) string {
	t.Helper()
	token, err := manager.Issue(domain.User{ID: 2, Role: domain.RoleCustomer})
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	return token
}
