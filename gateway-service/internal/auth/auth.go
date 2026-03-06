package auth

import "gateway-service/internal/domain"

type TokenService interface {
	VerifyAccessToken(token string) (*domain.TokenPayload, error)
}
