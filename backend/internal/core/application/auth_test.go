package application

import (
	"context"
	"errors"
	"testing"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

const testPasswordHash = "$2a$10$5UjJ07Y5xObBV8m0elYUmuYDu8Aj7eMTFnOdMnjnZM8NGB5uCcY.i"

type fakeUserRepository struct {
	user      domain.User
	err       error
	lastEmail string
}

func (f *fakeUserRepository) FindByEmail(_ context.Context, email string) (domain.User, error) {
	f.lastEmail = email
	return f.user, f.err
}

type fakeTokenManager struct {
	identity domain.Identity
}

func (f fakeTokenManager) Issue(user domain.User) (string, error) {
	return "token-for-" + string(user.Role), nil
}

func (f fakeTokenManager) Validate(string) (domain.Identity, error) {
	return f.identity, nil
}

func TestLogin(t *testing.T) {
	validUser := domain.User{ID: 2, Email: "alice@aurix.test", PasswordHash: testPasswordHash, Role: domain.RoleCustomer}
	errRepository := errors.New("database down")

	tests := []struct {
		name      string
		email     string
		password  string
		repoUser  domain.User
		repoErr   error
		wantToken string
		wantErr   error
	}{
		{name: "valid credentials", email: "alice@aurix.test", password: "password123", repoUser: validUser, wantToken: "token-for-customer"},
		{name: "email is normalized", email: "  ALICE@AURIX.TEST ", password: "password123", repoUser: validUser, wantToken: "token-for-customer"},
		{name: "wrong password", email: "alice@aurix.test", password: "wrong", repoUser: validUser, wantErr: ErrInvalidCredentials},
		{name: "unknown email", email: "nobody@aurix.test", password: "password123", repoErr: domain.ErrUserNotFound, wantErr: ErrInvalidCredentials},
		{name: "repository failure", email: "alice@aurix.test", password: "password123", repoErr: errRepository, wantErr: errRepository},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{user: tt.repoUser, err: tt.repoErr}
			useCase := NewLoginUseCase(repo, fakeTokenManager{})

			token, err := useCase.Login(context.Background(), tt.email, tt.password)
			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() && !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if token != tt.wantToken {
				t.Errorf("token = %q, want %q", token, tt.wantToken)
			}
			if repo.lastEmail != "alice@aurix.test" {
				t.Errorf("repository email = %q, want normalized alice@aurix.test", repo.lastEmail)
			}
		})
	}
}
