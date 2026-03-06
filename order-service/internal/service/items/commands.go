package items

import "github.com/shopspring/decimal"

type CreateItemCmd struct {
	CategoryID  uint64
	Name        string
	Description string
	Price       decimal.Decimal
	IsActive    bool
	PrepTimeSec int64
}

type UpdateItemPatch struct {
	CategoryID  *uint64
	Name        *string
	Description *string
	Price       *decimal.Decimal
	IsActive    *bool
	PrepTimeSec *int64
}
