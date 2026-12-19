package local

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const pendingFailure = "extension: incoming: %w"

func (l *Local) Pending(
	ctx context.Context,
) (
	entries []Entry,
	err error,
) {
	paths, err := l.incoming.Files()
	if err != nil {
		return nil, fmt.Errorf(pendingFailure, err)
	}
	for _, path := range paths {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		entries = append(entries, l.entryOf(ctx, path))
	}
	return entries, nil
}

func (l *Local) Discard(
	path string,
) error {
	return l.incoming.Discard(path)
}

func (l *Local) Quarantine(
	path string,
) error {
	return l.incoming.Quarantine(path)
}

func (l *Local) Changes(
	ctx context.Context,
) (
	changes <-chan struct{},
) {
	changes, err := l.incoming.Watch(ctx)
	if err == nil {
		return changes
	}
	l.logger.ErrorContext(ctx, "extension: watch incoming", "err", err)
	return closedChanges()
}

func (l *Local) entryOf(
	ctx context.Context,
	path string,
) Entry {
	if incoming.IsUninstallRequest(path) {
		return requestEntry(path)
	}
	unpacked, err := l.unpacker.Inspect(ctx, path)
	if err != nil {
		return Entry{Path: path, Kind: QueuedPackage, Invalid: err}
	}
	return Entry{
		Path:    path,
		Kind:    QueuedPackage,
		ID:      unpacked.ID,
		Release: releaseOf(unpacked.Version, unpacked.Digest),
	}
}

func requestEntry(
	path string,
) (
	entry Entry,
) {
	entry.Path = path
	entry.Kind = QueuedUninstall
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

func typed[T ~string](
	_ T,
	raw string,
) T {
	return T(raw)
}

func closedChanges() (
	closed <-chan struct{},
) {
	ended := make(chan struct{})
	close(ended)
	return ended
}
