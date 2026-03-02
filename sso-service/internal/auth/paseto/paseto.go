package paseto

import (
	"crypto/sha256"
	"time"

	"sso-service/internal/auth"
	"sso-service/internal/config"
	"sso-service/internal/domain"

	"aidanwoods.dev/go-paseto"
	"github.com/google/uuid"
)

type PasetoToken struct {
	key        paseto.V4SymmetricKey
	parser     *paseto.Parser
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func New(cfg *config.Token) (auth.TokenService, error) {
	if cfg.Secret == "" {
		return nil, domain.ErrTokenSecret
	}

	accessTTL, err := time.ParseDuration(cfg.AccessDuration)
	if err != nil {
		return nil, domain.ErrTokenDuration
	}

	refreshTTL, err := time.ParseDuration(cfg.RefreshDuration)
	if err != nil {
		return nil, domain.ErrTokenDuration
	}

	key, err := keyFromSecret(cfg.Secret)
	if err != nil {
		return nil, domain.ErrTokenCreation
	}

	parser := paseto.NewParser()

	return &PasetoToken{
		key:        key,
		parser:     &parser,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}, nil
}

func keyFromSecret(secret string) (paseto.V4SymmetricKey, error) {
	sum := sha256.Sum256([]byte(secret))
	return paseto.V4SymmetricKeyFromBytes(sum[:])
}

func (pt *PasetoToken) CreateAccessToken(user *domain.User) (string, error) {
	payload, err := pt.newPayload(user, domain.AccessToken)
	if err != nil {
		return "", err
	}
	return pt.encrypt(payload, pt.accessTTL)
}

func (pt *PasetoToken) CreateRefreshToken(user *domain.User) (string, error) {
	payload, err := pt.newPayload(user, domain.RefreshToken)
	if err != nil {
		return "", err
	}
	return pt.encrypt(payload, pt.refreshTTL)
}

func (pt *PasetoToken) newPayload(user *domain.User, tokenType domain.TokenType) (*domain.TokenPayload, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, domain.ErrTokenCreation
	}

	return &domain.TokenPayload{
		ID:     id,
		UserID: user.ID,
		Role:   user.Role,
		Type:   tokenType,
	}, nil
}

func (pt *PasetoToken) encrypt(payload *domain.TokenPayload, ttl time.Duration) (string, error) {
	token := paseto.NewToken()

	if err := token.Set("payload", payload); err != nil {
		return "", domain.ErrTokenCreation
	}

	issuedAt := time.Now().UTC()
	expiredAt := issuedAt.Add(ttl)

	token.SetIssuedAt(issuedAt)
	token.SetNotBefore(issuedAt)
	token.SetExpiration(expiredAt)

	return token.V4Encrypt(pt.key, nil), nil
}

func (pt *PasetoToken) VerifyAccessToken(token string) (*domain.TokenPayload, error) {
	payload, err := pt.verify(token)
	if err != nil {
		return nil, err
	}

	if payload.Type != domain.AccessToken {
		return nil, domain.ErrInvalidTokenType
	}

	return payload, nil
}

func (pt *PasetoToken) VerifyRefreshToken(token string) (*domain.TokenPayload, error) {
	payload, err := pt.verify(token)
	if err != nil {
		return nil, err
	}

	if payload.Type != domain.RefreshToken {
		return nil, domain.ErrInvalidTokenType
	}

	return payload, nil
}

func (pt *PasetoToken) verify(tokenStr string) (*domain.TokenPayload, error) {
	var payload *domain.TokenPayload

	parsedToken, err := pt.parser.ParseV4Local(pt.key, tokenStr, nil)
	if err != nil {
		if err.Error() == "this token has expired" {
			return nil, domain.ErrExpiredToken
		}
		return nil, domain.ErrInvalidToken
	}

	if err := parsedToken.Get("payload", &payload); err != nil {
		return nil, domain.ErrInvalidToken
	}

	return payload, nil
}
