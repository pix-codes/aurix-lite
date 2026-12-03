package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

var ErrInvalidCredentials = errors.New("application: invalid credentials")

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (domain.User, error)
}

type TokenManager interface {
	Issue(user domain.User) (string, error)
	Validate(token string) (domain.Identity, error)
}

type LoginUseCase struct {
	users  UserRepository
	tokens TokenManager
}

func NewLoginUseCase(users UserRepository, tokens TokenManager) *LoginUseCase {
	return &LoginUseCase{users: users, tokens: tokens}
}

func (u *LoginUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.users.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, domain.ErrUserNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", fmt.Errorf("application: login lookup: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}
	token, err := u.tokens.Issue(user)
	if err != nil {
		return "", fmt.Errorf("application: issue token: %w", err)
	}
	return token, nil
}
