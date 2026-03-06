package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type (
	ItemCategory struct {
		ID        uint64
		Name      string
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	Item struct {
		ID              uint64
		CategoryID      uint64
		Name            string
		Description     string
		Price           decimal.Decimal
		IsActive        bool
		PreparationTime time.Duration // db in sec
		CreatedAt       time.Time
		UpdatedAt       time.Time
	}
)
