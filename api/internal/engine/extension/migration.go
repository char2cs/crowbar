package extension

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

const migrateFailure = "extension: migrate %s: %w"

func (e *Extension) migrate(
	ctx context.Context,
	id extension.ID,
	from int,
) (
	err error,
) {
	opener, err := e.opener(ctx, id)
	if err != nil {
		return err
	}
	instance, err := opener.Open(ctx)
	if err != nil {
		return fmt.Errorf(migrateFailure, id, err)
	}
	instances := pool.New(opener, e.clock, e.reporter)
	defer func() {
		err = errors.Join(err, instance.Close(ctx), instances.Close(ctx))
	}()
	migrator := e.contract.Migrator(
		migrationPool{instances: instances},
		e.migrations,
		migrationSwap{unpacker: e.unpacker, registry: e.registry},
	)
	_, err = migrator.Migrate(ctx, contract.ExportMigrateRequest{
		Extension: id,
		From:      storageFrom(from),
		Instance:  instance,
	})
	if err != nil {
		return fmt.Errorf(migrateFailure, id, err)
	}
	return nil
}

func storageFrom(
	version int,
) uint32 {
	if version < 0 || version > math.MaxUint32 {
		return 0
	}
	return uint32(version)
}
