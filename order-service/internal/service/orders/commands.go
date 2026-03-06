package orders

type CreateOrderCmd struct {
	MenuID uint64
	Items  []CreateOrderItemCmd
}

type CreateOrderItemCmd struct {
	ItemID   uint64
	Quantity uint64
}

type ListOrdersQuery struct {
	Offset int
	Limit  int
}
