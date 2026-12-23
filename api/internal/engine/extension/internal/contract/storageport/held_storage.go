package storageport

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/held"
)

type heldStorage struct {
	owner   extension.ID
	base    StoragePorts
	mu      sync.Mutex
	entries *heldEntries
	blobs   *heldBlobs
}

func NewHeld(
	owner extension.ID,
	base StoragePorts,
) *heldStorage {
	storage := &heldStorage{owner: owner, base: base}
	storage.entries = &heldEntries{mu: &storage.mu, base: base.Entries, held: map[string]heldEntry{}}
	storage.blobs = &heldBlobs{mu: &storage.mu, base: base.Blobs, check: base.Commits, held: map[string]heldBlob{}}
	return storage
}

func (h *heldStorage) Ports() StoragePorts {
	return StoragePorts{
		Entries: h.entries,
		Writes:  h.entries,
		Batches: h.entries,
		Blobs:   h.blobs,
		Puts:    h.blobs,
		Usage:   h,
		Commits: h.base.Commits,
	}
}

func (h *heldStorage) Used(
	ctx context.Context,
	owner extension.ID,
) (
	bytes uint64,
	err error,
) {
	stored, err := h.base.Usage.Used(ctx, owner)
	if err != nil {
		return 0, fmt.Errorf("held storage: usage of %s: %w", owner, err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	grown := int64(stored) + int64(h.entries.growth()) + int64(h.blobs.growth())
	return uint64(max(grown, 0)), nil
}

func (h *heldStorage) Changes() held.Changes {
	h.mu.Lock()
	defer h.mu.Unlock()
	return held.Changes{Entries: h.entries.changes(), Blobs: h.blobs.changes()}
}
