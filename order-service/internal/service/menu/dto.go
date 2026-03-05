package menu

import (
	"time"

	"order-service/internal/domain"

	"github.com/shopspring/decimal"
)

type MenuRowDTO struct {
	ID        uint64          `json:"id"`
	Kind      domain.MenuKind `json:"kind"`
	Subkind   string          `json:"subkind"`
	Name      string          `json:"name"`
	IsActive  bool            `json:"is_active"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type MenuDTO struct {
	Menu       MenuRowDTO             `json:"menu"`
	Categories []CategoryDTO          `json:"categories"`
	Items      []MenuAggregateItemDTO `json:"items"`
}

type CategoryDTO struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type MenuAggregateItemDTO struct {
	MenuItem MenuItemDTO `json:"menu_item"`
	Item     ItemDTO     `json:"item"`
	Category CategoryDTO `json:"category"`
}

type MenuItemDTO struct {
	ID          uint64          `json:"id"`
	MenuID      uint64          `json:"menu_id"`
	ItemID      uint64          `json:"item_id"`
	Price       decimal.Decimal `json:"price"`
	IsAvailable bool            `json:"is_available"`
}

type ItemDTO struct {
	ID          uint64          `json:"id"`
	CategoryID  uint64          `json:"category_id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Price       decimal.Decimal `json:"price"`
	IsActive    bool            `json:"is_active"`
	PrepTimeSec int64           `json:"prep_time_sec"`
}
