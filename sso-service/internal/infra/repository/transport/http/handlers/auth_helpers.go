package handlers

import (
	"strings"

	"sso-service/internal/auth"
	"sso-service/internal/domain"

	"github.com/gin-gonic/gin"
)

func AbortWithError(ctx *gin.Context, err error) {
	handleAbort(ctx, err)
}

func ParseAndValidateAuthorization(authHeader string, ts auth.TokenService) (*domain.TokenPayload, error) {
	if authHeader == "" {
		return nil, domain.ErrEmptyAuthorizationHeader
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 {
		return nil, domain.ErrInvalidAuthorizationHeader
	}

	if strings.ToLower(parts[0]) != "bearer" {
		return nil, domain.ErrInvalidAuthorizationType
	}

	token := strings.TrimSpace(parts[1])
	if token == "" {
		return nil, domain.ErrInvalidAuthorizationHeader
	}

	return ts.VerifyAccessToken(token)
}
