package domain

import (
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/x/mongo/driver/uuid"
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
