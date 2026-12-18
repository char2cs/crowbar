package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const pendingFailure = "extension: incoming: %w"

type Incoming struct {
	extension *Extension
}

func NewIncoming(
	extension *Extension,
) *Incoming {
	return &Incoming{extension: extension}
}

func (i *Incoming) Pending(
	ctx context.Context,
) (
	entries []local.Entry,
	err error,
) {
	paths, err := i.extension.incoming.Files()
	if err != nil {
		return nil, fmt.Errorf(pendingFailure, err)
	}
	for _, path := range paths {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		entries = append(entries, i.entryOf(ctx, path))
	}
	return entries, nil
}

func (i *Incoming) entryOf(
	ctx context.Context,
	path string,
) local.Entry {
	if incoming.IsUninstallRequest(path) {
		return requestEntry(path)
	}
	unpacked, err := i.extension.unpacker.Inspect(ctx, path)
	if err != nil {
		return local.Entry{Path: path, Kind: local.QueuedPackage, Invalid: err}
	}
	return local.Entry{
		Path:    path,
		Kind:    local.QueuedPackage,
		ID:      unpacked.ID,
		Release: releaseOf(unpacked.Version, unpacked.Digest),
	}
}

func requestEntry(
	path string,
) (
	entry local.Entry,
) {
	entry.Path = path
	entry.Kind = local.QueuedUninstall
	request, err := incoming.ReadUninstallRequest(path)
	if err != nil {
		entry.Invalid = err
		return entry
	}
	entry.Release = releaseOf(request.Version, request.Digest)
	entry.ID, entry.Invalid = domain.NewExtensionID(request.ID)
	return entry
}

func releaseOf(
	version string,
	digest string,
) (
	release registry.Release,
) {
	release.Version = typed(release.Version, version)
	release.Digest = digest
	return release
}

func (i *Incoming) Discard(
	path string,
) error {
	return i.extension.incoming.Discard(path)
}

func (i *Incoming) Quarantine(
	path string,
) error {
	return i.extension.incoming.Quarantine(path)
}

func (i *Incoming) Changes(
	ctx context.Context,
) (
	changes <-chan struct{},
) {
	changes, err := i.extension.incoming.Watch(ctx)
	if err == nil {
		return changes
	}
	i.extension.logger.ErrorContext(ctx, "extension: watch incoming", "err", err)
	return closedChanges()
}

func closedChanges() (
	closed <-chan struct{},
) {
	ended := make(chan struct{})
	close(ended)
	return ended
}
