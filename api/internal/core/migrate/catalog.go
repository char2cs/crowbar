package migrate

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/catalog"
)

func NewCatalog(
	steps ...Step,
) (
	*Catalog,
	error,
) {
	return catalog.New(steps...)
}
