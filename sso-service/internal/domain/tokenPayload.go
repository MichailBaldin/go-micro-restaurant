package domain

import "github.com/google/uuid"

type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

type TokenPayload struct {
	ID     uuid.UUID
	UserID uint64
	Role   UserRole
	Type   TokenType
}
