package paseto

import (
	"crypto/sha256"
	"errors"

	"gateway-service/internal/auth"
	"gateway-service/internal/domain"

	"aidanwoods.dev/go-paseto"
)

type Token struct {
	key    paseto.V4SymmetricKey
	parser *paseto.Parser
}

func New(secret string) (auth.TokenService, error) {
	if secret == "" {
		return nil, errors.New("token secret is empty")
	}

	sum := sha256.Sum256([]byte(secret))
	key, err := paseto.V4SymmetricKeyFromBytes(sum[:])
	if err != nil {
		return nil, err
	}
	parser := paseto.NewParser()
	return &Token{
		key:    key,
		parser: &parser,
	}, nil
}

func (t *Token) VerifyAccessToken(tokenStr string) (*domain.TokenPayload, error) {
	var payload *domain.TokenPayload

	parsed, err := t.parser.ParseV4Local(t.key, tokenStr, nil)
	if err != nil {
		return nil, err
	}
	if err := parsed.Get("payload", &payload); err != nil {
		return nil, err
	}
	if payload == nil || payload.Type != domain.AccessToken {
		return nil, errors.New("invalid access token")
	}
	return payload, nil
}
