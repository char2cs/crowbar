package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type migrationSwap struct {
	unpacker *bundle.Unpacker
	registry *registry.Registry
}

func (s migrationSwap) Restore(
	ctx context.Context,
	id extension.ID,
) (
	restored bool,
	err error,
) {
	if err = s.unpacker.Rollback(id); err != nil {
		return false, err
	}
	if err = s.registry.Unstage(ctx, id); err != nil {
		return false, err
	}
	return true, nil
}
