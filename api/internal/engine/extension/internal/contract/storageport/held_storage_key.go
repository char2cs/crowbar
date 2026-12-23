package storageport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type heldStorageKey struct{}

func WithHeld(
	ctx context.Context,
	storage *heldStorage,
) (
	inside context.Context,
) {
	return context.WithValue(ctx, heldStorageKey{}, storage)
}

func HeldFor(
	ctx context.Context,
	owner extension.ID,
) (
	ports StoragePorts,
	inside bool,
) {
	storage, inside := ctx.Value(heldStorageKey{}).(*heldStorage)
	if !inside || storage.owner != owner {
		return StoragePorts{}, false
	}
	return storage.Ports(), true
}
