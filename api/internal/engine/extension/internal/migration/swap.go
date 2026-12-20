package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Swap struct {
	Unpacker bundle.Unpacker
	Registry *registry.Registry
}

func (s Swap) Restore(
	ctx context.Context,
	id extension.ID,
) (
	restored bool,
	err error,
) {
	if err = s.Unpacker.Rotation.Rollback(id); err != nil {
		return false, err
	}
	if err = s.Registry.Unstage(ctx, id); err != nil {
		return false, err
	}
	return true, nil
}
