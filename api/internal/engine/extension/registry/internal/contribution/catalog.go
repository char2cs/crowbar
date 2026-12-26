package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/catalog"
)

func NewCatalog(
	order func(a, b string) int,
) Catalog {
	return catalog.New(order)
}
