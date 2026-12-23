package overlay

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
)

type blobs struct {
	mu    *sync.Mutex
	base  storage.BlobReader
	check storage.Committer
	held  map[string]record
}

func (b *blobs) GetBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
) (
	data []byte,
	found bool,
	err error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if current, known := b.held[key]; known {
		return bytes.Clone(current.value), !current.deleted, nil
	}
	return b.base.GetBlob(ctx, owner, key)
}

func (b *blobs) ListBlobs(
	ctx context.Context,
	owner extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	stored, err := b.base.ListBlobs(ctx, owner, prefix)
	if err != nil {
		return nil, fmt.Errorf("overlay: list blobs %q: %w", prefix, err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return merged(stored, prefix, b.held), nil
}

func (b *blobs) PutBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
	data []byte,
) error {
	if err := b.check.Check(key, data); err != nil {
		return fmt.Errorf("overlay: %w", err)
	}
	return b.hold(ctx, owner, key, record{value: bytes.Clone(data)})
}

func (b *blobs) DeleteBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
) error {
	return b.hold(ctx, owner, key, record{deleted: true})
}

func (b *blobs) hold(
	ctx context.Context,
	owner extension.ID,
	key string,
	next record,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	current, known := b.held[key]
	next.stored = current.stored
	if !known {
		data, _, err := b.base.GetBlob(ctx, owner, key)
		if err != nil {
			return fmt.Errorf("overlay: read blob %s: %w", key, err)
		}
		next.stored = len(data)
	}
	b.held[key] = next
	return nil
}

func (b *blobs) changes() (
	changed []changeset.Blob,
) {
	for _, key := range slices.Sorted(maps.Keys(b.held)) {
		current := b.held[key]
		changed = append(changed, changeset.Blob{Key: key, Data: current.value, Deleted: current.deleted})
	}
	return changed
}
