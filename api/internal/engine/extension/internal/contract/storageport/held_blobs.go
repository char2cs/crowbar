package storageport

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/held"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
)

type heldBlob struct {
	data    []byte
	deleted bool
	stored  int
}

type heldBlobs struct {
	mu    *sync.Mutex
	base  storage.BlobReader
	check storage.Committer
	held  map[string]heldBlob
}

func (b *heldBlobs) GetBlob(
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
		return bytes.Clone(current.data), !current.deleted, nil
	}
	return b.base.GetBlob(ctx, owner, key)
}

func (b *heldBlobs) ListBlobs(
	ctx context.Context,
	owner extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	stored, err := b.base.ListBlobs(ctx, owner, prefix)
	if err != nil {
		return nil, fmt.Errorf("held storage: list blobs %q: %w", prefix, err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	listed := map[string]bool{}
	for _, key := range stored {
		listed[key] = true
	}
	for key, current := range b.held {
		listed[key] = !current.deleted && strings.HasPrefix(key, prefix)
	}
	maps.DeleteFunc(listed, func(_ string, live bool) bool { return !live })
	return slices.Sorted(maps.Keys(listed)), nil
}

func (b *heldBlobs) PutBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
	data []byte,
) error {
	if err := b.check.Check(key, data); err != nil {
		return fmt.Errorf("held storage: %w", err)
	}
	return b.hold(ctx, owner, key, heldBlob{data: bytes.Clone(data)})
}

func (b *heldBlobs) DeleteBlob(
	ctx context.Context,
	owner extension.ID,
	key string,
) error {
	return b.hold(ctx, owner, key, heldBlob{deleted: true})
}

func (b *heldBlobs) hold(
	ctx context.Context,
	owner extension.ID,
	key string,
	next heldBlob,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	current, known := b.held[key]
	next.stored = current.stored
	if !known {
		data, _, err := b.base.GetBlob(ctx, owner, key)
		if err != nil {
			return fmt.Errorf("held storage: read blob %s: %w", key, err)
		}
		next.stored = len(data)
	}
	b.held[key] = next
	return nil
}

func (b *heldBlobs) growth() (
	bytes int,
) {
	for _, current := range b.held {
		bytes += len(current.data) - current.stored
	}
	return bytes
}

func (b *heldBlobs) changes() (
	changed []held.Blob,
) {
	for _, key := range slices.Sorted(maps.Keys(b.held)) {
		current := b.held[key]
		changed = append(changed, held.Blob{Key: key, Data: current.data, Deleted: current.deleted})
	}
	return changed
}
