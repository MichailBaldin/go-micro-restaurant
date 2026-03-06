package items

import (
	"time"

	"github.com/shopspring/decimal"
)

type ItemDTO struct {
	ID          uint64
	CategoryID  uint64
	Name        string
	Description string
	Price       decimal.Decimal
	IsActive    bool
	PrepTimeSec int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
