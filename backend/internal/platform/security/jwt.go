package security

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

var ErrInvalidToken = errors.New("security: invalid token")

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

type authClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func NewJWTManager(secret string, ttl time.Duration) (*JWTManager, error) {
	if len(secret) < 32 {
		return nil, errors.New("security: JWT secret must contain at least 32 bytes")
	}
	if ttl <= 0 {
		return nil, errors.New("security: JWT TTL must be positive")
	}
	return &JWTManager{secret: []byte(secret), ttl: ttl}, nil
}

func (m *JWTManager) Issue(user domain.User) (string, error) {
	now := time.Now()
	claims := authClaims{
		Role: string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(user.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("security: sign token: %w", err)
	}
	return token, nil
}

func (m *JWTManager) Validate(tokenString string) (domain.Identity, error) {
	var claims authClaims
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		return m.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !token.Valid {
		return domain.Identity{}, ErrInvalidToken
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return domain.Identity{}, ErrInvalidToken
	}
	role := domain.Role(claims.Role)
	if role != domain.RoleCustomer && role != domain.RoleStaff {
		return domain.Identity{}, ErrInvalidToken
	}
	return domain.Identity{UserID: userID, Role: role}, nil
}
