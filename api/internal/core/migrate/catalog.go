package migrate

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

func NewCatalog(
	steps ...step.Step,
) (
	*catalog.Catalog,
	error,
) {
	return catalog.New(steps...)
}
