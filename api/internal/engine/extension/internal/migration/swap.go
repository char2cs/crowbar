package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type MigrationSwap struct {
	Unpacker *bundle.Unpacker
	Registry *registry.Registry
}

func (s MigrationSwap) Restore(
	ctx context.Context,
	id domain.ExtensionID,
) (
	restored bool,
	err error,
) {
	if err = s.Unpacker.Rollback(id); err != nil {
		return false, err
	}
	if err = s.Registry.Unstage(ctx, id); err != nil {
		return false, err
	}
	return true, nil
}
