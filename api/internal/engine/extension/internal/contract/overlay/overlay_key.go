package overlay

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
)

type overlayKey struct{}

func With(
	ctx context.Context,
	held *overlay,
) (
	inside context.Context,
) {
	return context.WithValue(ctx, overlayKey{}, held)
}

func For(
	ctx context.Context,
	owner extension.ID,
) (
	ports storageport.StoragePorts,
	inside bool,
) {
	held, inside := ctx.Value(overlayKey{}).(*overlay)
	if !inside || held.owner != owner {
		return storageport.StoragePorts{}, false
	}
	return held.Ports(), true
}
