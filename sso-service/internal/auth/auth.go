package auth

import (
	"context"

	"sso-service/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type TokenService interface {
	CreateAccessToken(user *domain.User) (string, error)
	CreateRefreshToken(user *domain.User) (string, error)
	VerifyAccessToken(token string) (*domain.TokenPayload, error)
	VerifyRefreshToken(token string) (*domain.TokenPayload, error)
}

type AuthService interface {
	Register(ctx context.Context, name, email, password string) (accessToken, refreshToken string, err error)
	Login(ctx context.Context, email, password string) (accessToken, refreshToken string, err error)
	ValidateAccess(ctx context.Context, accessToken string) (*domain.TokenPayload, error)
	RefreshAccess(ctx context.Context, refreshToken string) (newAccessToken string, err error)
}

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func ComparePassword(password, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
