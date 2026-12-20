package extension

import (
	"github.com/char2cs/crowbar/api/internal/adapter"
	engineextension "github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func extensionStores(
	in stack.Layers,
) (
	stores engineextension.Stores,
	err error,
) {
	db := in.Adapters.Store(adapter.Extension)
	if stores.Idempotency, err = data.OpenRows[engineextension.IdempotencyRecord](db); err != nil {
		return stores, err
	}
	if stores.Migration, err = data.OpenRows[engineextension.MigrationRecord](db); err != nil {
		return stores, err
	}
	if stores.Constraints, err = data.OpenRows[engineextension.ConstraintRecord](db); err != nil {
		return stores, err
	}
	if stores.Revisions, err = data.OpenRows[engineextension.RevisionRecord](db); err != nil {
		return stores, err
	}
	return stores, engineextension.MigrateDecorations(db)
}
