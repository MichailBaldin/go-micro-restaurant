package menu

import "order-service/internal/domain"

type CreateMenuCmd struct {
	Kind    domain.MenuKind
	Subkind string
	Name    string
}

type UpdateMenuPatch struct {
	Kind    *domain.MenuKind
	Subkind *string
	Name    *string
}
