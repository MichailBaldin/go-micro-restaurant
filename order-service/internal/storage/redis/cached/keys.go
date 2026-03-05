package cached

import (
	"fmt"
	"strings"

	"order-service/internal/domain"
)

const menuActivePrefix = "menu:active:"

const (
	itemPrefix  = "item:"
	orderPrefix = "order:"
)

func menuActiveKey(kind domain.MenuKind, subkind string) string {
	subkind = strings.TrimSpace(subkind)
	subkind = strings.ReplaceAll(subkind, ":", "_")
	return fmt.Sprintf("%s%s:%s", menuActivePrefix, string(kind), subkind)
}

func menuActiveKeyPrefixPattern() string {
	return menuActivePrefix + "*"
}

func itemKey(id uint64) string {
	return fmt.Sprintf("%s%d", itemPrefix, id)
}

func orderKey(id uint64) string {
	return fmt.Sprintf("%s%d", orderPrefix, id)
}
