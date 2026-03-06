package domain

import (
	"github.com/google/uuid"
)

type UserRole string

type TokenType string

const (
	Admin  UserRole = "admin"
	Client UserRole = "client"

	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

type TokenPayload struct {
	ID     uuid.UUID
	UserID uint64
	Role   UserRole
	Type   TokenType
}
