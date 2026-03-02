package service

import (
	"context"
	"time"

	"sso-service/internal/auth"
	"sso-service/internal/domain"
)

type AuthService struct {
	users   UserRepository
	refresh RefreshRepository
	ts      auth.TokenService

	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewAuthService(
	users UserRepository,
	refresh RefreshRepository,
	ts auth.TokenService,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) *AuthService {
	return &AuthService{
		users:      users,
		refresh:    refresh,
		ts:         ts,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (as *AuthService) Register(ctx context.Context, name, email, password string) (string, string, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", "", domain.ErrInternal
	}

	user, err := as.users.CreateUser(ctx, &domain.User{
		Name:     name,
		Email:    email,
		Password: hash,
	})
	if err != nil {
		return "", "", err
	}

	return as.issueTokens(ctx, user)
}

func (as *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	user, err := as.users.GetUserByEmail(ctx, email)
	if err != nil {
		if err == domain.ErrDataNotFound {
			return "", "", domain.ErrInvalidCredentials
		}
		return "", "", domain.ErrInternal
	}

	if err := auth.ComparePassword(password, user.Password); err != nil {
		return "", "", domain.ErrInvalidCredentials
	}

	return as.issueTokens(ctx, user)
}

func (as *AuthService) ValidateAccess(ctx context.Context, accessToken string) (*domain.TokenPayload, error) {
	_ = ctx
	return as.ts.VerifyAccessToken(accessToken)
}

func (as *AuthService) RefreshAccess(ctx context.Context, refreshToken string) (string, error) {
	payload, err := as.ts.VerifyRefreshToken(refreshToken)
	if err != nil {
		return "", err
	}

	userID, err := as.refresh.GetUserID(ctx, payload.ID)
	if err != nil {
		return "", err
	}

	if userID != payload.UserID {
		return "", domain.ErrInvalidToken
	}

	user, err := as.users.GetUserByID(ctx, payload.UserID)
	if err != nil {
		return "", domain.ErrInternal
	}

	newAccess, err := as.ts.CreateAccessToken(user)
	if err != nil {
		return "", domain.ErrTokenCreation
	}

	return newAccess, nil
}

func (as *AuthService) ValidateAccessOrRefresh(ctx context.Context, accessToken, refreshToken string) (*domain.TokenPayload, string, error) {
	payload, err := as.ts.VerifyAccessToken(accessToken)
	if err == nil {
		return payload, "", nil
	}

	newAccess, err := as.RefreshAccess(ctx, refreshToken)
	if err != nil {
		return nil, "", err
	}

	newPayload, err := as.ts.VerifyAccessToken(newAccess)
	if err != nil {
		return nil, "", err
	}

	return newPayload, newAccess, nil
}

func (as *AuthService) issueTokens(ctx context.Context, user *domain.User) (string, string, error) {
	access, err := as.ts.CreateAccessToken(user)
	if err != nil {
		return "", "", domain.ErrTokenCreation
	}

	refresh, err := as.ts.CreateRefreshToken(user)
	if err != nil {
		return "", "", domain.ErrTokenCreation
	}

	refreshPayload, err := as.ts.VerifyRefreshToken(refresh)
	if err != nil {
		return "", "", domain.ErrTokenCreation
	}

	if err := as.refresh.Save(ctx, refreshPayload.ID, user.ID, as.refreshTTL); err != nil {
		return "", "", domain.ErrInternal
	}

	return access, refresh, nil
}
