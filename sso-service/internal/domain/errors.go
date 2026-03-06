package domain

import "errors"

var (
	ErrConflictingData    = errors.New("data conflicts with existing data in unique column")
	ErrDataNotFound       = errors.New("data not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInternal           = errors.New("internal error")

	ErrTokenCreation = errors.New("error creating token")
	ErrTokenDuration = errors.New("invalid token duration format")
	ErrTokenSecret   = errors.New("token secret is empty")

	ErrExpiredToken     = errors.New("token has expired")
	ErrInvalidToken     = errors.New("token is invalid")
	ErrInvalidTokenType = errors.New("token type is invalid")

	ErrRefreshNotFound            = errors.New("refresh token not found")
	ErrUnauthorized               = errors.New("unauthorized")
	ErrForbidden                  = errors.New("forbidden")
	ErrEmptyAuthorizationHeader   = errors.New("authorization header is empty")
	ErrInvalidAuthorizationHeader = errors.New("authorization header is invalid")
	ErrInvalidAuthorizationType   = errors.New("authorization type is invalid")
	ErrNoUpdatedData              = errors.New("no data provided for update")
)
