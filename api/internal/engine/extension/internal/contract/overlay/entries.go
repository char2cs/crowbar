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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
)

type entries struct {
	mu   *sync.Mutex
	base storage.EntryReader
	held map[string]record
}

func (e *entries) Get(
	ctx context.Context,
	owner extension.ID,
	key string,
) (
	entry storageop.Entry,
	found bool,
	err error,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	current, err := e.current(ctx, owner, key)
	if err != nil {
		return storageop.Entry{}, false, err
	}
	return storageop.Entry{Value: bytes.Clone(current.value), Revision: current.revision}, !current.deleted, nil
}

func (e *entries) current(
	ctx context.Context,
	owner extension.ID,
	key string,
) (
	current record,
	err error,
) {
	if current, known := e.held[key]; known {
		return current, nil
	}
	entry, found, err := e.base.Get(ctx, owner, key)
	if err != nil {
		return record{}, fmt.Errorf("overlay: read %s: %w", key, err)
	}
	return record{value: entry.Value, revision: entry.Revision, deleted: !found, stored: len(entry.Value)}, nil
}

func (e *entries) List(
	ctx context.Context,
	owner extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	stored, err := e.base.List(ctx, owner, prefix)
	if err != nil {
		return nil, fmt.Errorf("overlay: list %q: %w", prefix, err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return merged(stored, prefix, e.held), nil
}

func (e *entries) Set(
	ctx context.Context,
	owner extension.ID,
	key string,
	value []byte,
	ifRevision *uint64,
) (
	revision uint64,
	err error,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	op := storageop.StorageOp{Kind: storageop.StorageSet, Key: key, Value: value, IfRevision: ifRevision}
	return e.apply(ctx, owner, e.held, op)
}

func (e *entries) Delete(
	ctx context.Context,
	owner extension.ID,
	key string,
	ifRevision *uint64,
) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	op := storageop.StorageOp{Kind: storageop.StorageDelete, Key: key, IfRevision: ifRevision}
	_, err := e.apply(ctx, owner, e.held, op)
	return err
}

func (e *entries) Batch(
	ctx context.Context,
	owner extension.ID,
	ops []storageop.StorageOp,
) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	next := maps.Clone(e.held)
	for _, op := range ops {
		if _, err := e.apply(ctx, owner, next, op); err != nil {
			return fmt.Errorf("overlay: batch: %w", err)
		}
	}
	e.held = next
	return nil
}

func (e *entries) apply(
	ctx context.Context,
	owner extension.ID,
	into map[string]record,
	op storageop.StorageOp,
) (
	revision uint64,
	err error,
) {
	current, known := into[op.Key]
	if !known {
		if current, err = e.current(ctx, owner, op.Key); err != nil {
			return 0, err
		}
	}
	if conflicts(op.IfRevision, current) {
		return 0, storageop.Conflict{Revision: current.revision}
	}
	removal := op.Kind == storageop.StorageDelete
	if removal && current.deleted {
		return 0, nil
	}
	next := record{revision: current.revision + 1, deleted: removal, stored: current.stored}
	if !removal {
		next.value = bytes.Clone(op.Value)
	}
	into[op.Key] = next
	if removal {
		return 0, nil
	}
	return next.revision, nil
}

func conflicts(
	ifRevision *uint64,
	current record,
) bool {
	if ifRevision == nil || *ifRevision == current.revision {
		return false
	}
	return !current.deleted || current.revision == 0 || *ifRevision != 0
}

func (e *entries) changes() (
	changed []changeset.Entry,
) {
	for _, key := range slices.Sorted(maps.Keys(e.held)) {
		current := e.held[key]
		changed = append(changed, changeset.Entry{Key: key, Value: current.value, Revision: current.revision, Deleted: current.deleted})
	}
	return changed
}
