package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migratorport"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type rollbackSwap struct {
	unpacker bundle.Unpacker
	registry registry.Registry
}

func NewSwap(
	unpacker bundle.Unpacker,
	installed registry.Registry,
) migratorport.ExportMigrateSwap {
	return rollbackSwap{unpacker: unpacker, registry: installed}
}

func (s rollbackSwap) Restore(
	ctx context.Context,
	id extension.ID,
) (
	restored bool,
	err error,
) {
	held, err := s.registry.Records.Find(ctx, id)
	if err != nil {
		return false, err
	}
	if held == nil || held.Staged == nil {
		return false, nil
	}
	if err = s.unpacker.Rotation.Rollback(id); err != nil {
		return false, err
	}
	if err = s.registry.Staging.Unstage(ctx, id); err != nil {
		return false, err
	}
	return true, nil
}
