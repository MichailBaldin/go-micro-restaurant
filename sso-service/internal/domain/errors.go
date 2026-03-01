package domain

import "errors"

var (
	ErrConflictingData = errors.New("data conflicts with existing data in unique column")
	ErrDataNotFound    = errors.New("data not found")
)
