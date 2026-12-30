package extension

import (
	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func extensionStores(
	in stack.Layers,
) (
	stores wire.Stores,
	err error,
) {
	db := in.Adapters.Store(adapter.Extension)
	if stores.Alarms, err = data.OpenRows[record.Alarm](db); err != nil {
		return stores, err
	}
	if stores.Idempotency, err = data.OpenRows[record.Idempotency](db); err != nil {
		return stores, err
	}
	if stores.Migration, err = data.OpenRows[record.Migration](db); err != nil {
		return stores, err
	}
	if stores.Constraints, err = data.OpenRows[record.Constraint](db); err != nil {
		return stores, err
	}
	if stores.Revisions, err = data.OpenRows[record.Revision](db); err != nil {
		return stores, err
	}
	return stores, wire.Migrate(db)
}
