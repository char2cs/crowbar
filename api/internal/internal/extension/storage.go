package extension

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
)

func extensionStorage(
	in stack.Layers,
) (
	ports wire.StoragePorts,
	storage *adapterextension.Storage,
	err error,
) {
	db := in.Adapters.Store(adapter.Extension)
	entries, err := adapterextension.NewEntries(db)
	if err != nil {
		return ports, nil, fmt.Errorf("storage entries: %w", err)
	}
	blobs, err := adapterextension.NewBlobs(db, in.Adapters.Blobs(), in.Adapters.Blobs())
	if err != nil {
		return ports, nil, fmt.Errorf("storage blobs: %w", err)
	}
	return wire.StoragePorts{
		Entries: entries, Writes: entries, Batches: entries,
		Blobs: blobs, Puts: blobs, Usage: adapterextension.NewUsage(db),
	}, adapterextension.NewStorage(entries, blobs), nil
}
