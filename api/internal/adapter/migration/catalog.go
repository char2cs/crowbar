package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migratecatalog "github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
)

func Catalog() (
	*migratecatalog.Catalog,
	error,
) {
	cat, err := migrate.NewCatalog(catalog.Steps()...)
	if err != nil {
		return nil, fmt.Errorf("migration: catalog: %w", err)
	}
	return cat, nil
}
