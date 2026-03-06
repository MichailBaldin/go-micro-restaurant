package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type MenuKind string

const (
	MenuKindMain      MenuKind = "main"
	MenuKindBreakfast MenuKind = "breakfast"
	MenuKindOther     MenuKind = "other"
)

type (
	Menu struct {
		ID        uint64
		Kind      MenuKind
		Subkind   string
		Name      string
		IsActive  bool
		CreatedAt time.Time
		UpdatedAt time.Time
	}

	MenuItem struct {
		ID          uint64
		MenuID      uint64
		ItemID      uint64
		Price       decimal.Decimal
		IsAvailable bool
		CreatedAt   time.Time
		UpdatedAt   time.Time
	}
)
