package overlay

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
)

type overlay struct {
	owner   extension.ID
	base    storageport.StoragePorts
	mu      sync.Mutex
	entries *entries
	blobs   *blobs
}

func New(
	owner extension.ID,
	base storageport.StoragePorts,
) (
	built *overlay,
) {
	built = &overlay{owner: owner, base: base}
	built.entries = &entries{mu: &built.mu, base: base.Entries, held: map[string]record{}}
	built.blobs = &blobs{mu: &built.mu, base: base.Blobs, check: base.Commits, held: map[string]record{}}
	return built
}

func (o *overlay) Ports() storageport.StoragePorts {
	return storageport.StoragePorts{
		Entries: o.entries,
		Writes:  o.entries,
		Batches: o.entries,
		Blobs:   o.blobs,
		Puts:    o.blobs,
		Usage:   o,
		Commits: o.base.Commits,
	}
}

func (o *overlay) Used(
	ctx context.Context,
	owner extension.ID,
) (
	used uint64,
	err error,
) {
	stored, err := o.base.Usage.Used(ctx, owner)
	if err != nil {
		return 0, fmt.Errorf("overlay: usage of %s: %w", owner, err)
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	grown := growth(o.entries.held) + growth(o.blobs.held)
	if grown >= 0 {
		return stored + uint64(grown), nil
	}
	return stored - min(stored, uint64(-grown)), nil
}

func (o *overlay) Changes() changeset.Changes {
	o.mu.Lock()
	defer o.mu.Unlock()
	return changeset.Changes{Entries: o.entries.changes(), Blobs: o.blobs.changes()}
}
