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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
)

type heldEntry struct {
	value    []byte
	revision uint64
	deleted  bool
	stored   int
}

type heldEntries struct {
	mu   *sync.Mutex
	base storage.EntryReader
	held map[string]heldEntry
}

func (e *heldEntries) Get(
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

func (e *heldEntries) current(
	ctx context.Context,
	owner extension.ID,
	key string,
) (
	current heldEntry,
	err error,
) {
	if current, known := e.held[key]; known {
		return current, nil
	}
	entry, found, err := e.base.Get(ctx, owner, key)
	if err != nil {
		return heldEntry{}, fmt.Errorf("held storage: read %s: %w", key, err)
	}
	return heldEntry{value: entry.Value, revision: entry.Revision, deleted: !found, stored: len(entry.Value)}, nil
}

func (e *heldEntries) List(
	ctx context.Context,
	owner extension.ID,
	prefix string,
) (
	keys []string,
	err error,
) {
	stored, err := e.base.List(ctx, owner, prefix)
	if err != nil {
		return nil, fmt.Errorf("held storage: list %q: %w", prefix, err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	listed := map[string]bool{}
	for _, key := range stored {
		listed[key] = true
	}
	for key, current := range e.held {
		listed[key] = !current.deleted && strings.HasPrefix(key, prefix)
	}
	maps.DeleteFunc(listed, func(_ string, live bool) bool { return !live })
	return slices.Sorted(maps.Keys(listed)), nil
}

func (e *heldEntries) Set(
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

func (e *heldEntries) Delete(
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

func (e *heldEntries) Batch(
	ctx context.Context,
	owner extension.ID,
	ops []storageop.StorageOp,
) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	next := maps.Clone(e.held)
	for _, op := range ops {
		if _, err := e.apply(ctx, owner, next, op); err != nil {
			return fmt.Errorf("held storage: batch: %w", err)
		}
	}
	e.held = next
	return nil
}

func (e *heldEntries) apply(
	ctx context.Context,
	owner extension.ID,
	into map[string]heldEntry,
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
	next := heldEntry{revision: current.revision + 1, deleted: removal, stored: current.stored}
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
	current heldEntry,
) bool {
	if ifRevision == nil || *ifRevision == current.revision {
		return false
	}
	return !current.deleted || current.revision == 0 || *ifRevision != 0
}

func (e *heldEntries) growth() (
	bytes int,
) {
	for _, current := range e.held {
		bytes += len(current.value) - current.stored
	}
	return bytes
}

func (e *heldEntries) changes() (
	changed []held.Entry,
) {
	for _, key := range slices.Sorted(maps.Keys(e.held)) {
		current := e.held[key]
		changed = append(changed, held.Entry{Key: key, Value: current.value, Revision: current.revision, Deleted: current.deleted})
	}
	return changed
}
