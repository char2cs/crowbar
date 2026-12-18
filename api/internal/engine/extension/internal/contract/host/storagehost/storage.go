package storagehost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/undolog"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/storageop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	emptyStorageKey  = "storage key is empty"
	storageFullShape = "storage: %s: %w"
)

type Storage interface {
	Get(
		ctx context.Context,
		key string,
	) (
		result runtime.Result[*runtime.StorageEntry, runtime.Error],
		err error,
	)
	List(
		ctx context.Context,
		prefix string,
	) (
		result runtime.Result[[]string, runtime.Error],
		err error,
	)
	Batch(
		ctx context.Context,
		ops []runtime.StorageOp,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	BlobPut(
		ctx context.Context,
		key string,
		data []uint8,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	BlobGet(
		ctx context.Context,
		key string,
	) (
		result runtime.Result[*[]uint8, runtime.Error],
		err error,
	)
	BlobDelete(
		ctx context.Context,
		key string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	BlobList(
		ctx context.Context,
		prefix string,
	) (
		result runtime.Result[[]string, runtime.Error],
		err error,
	)
	Set(
		ctx context.Context,
		key string,
		value []uint8,
		ifRevision *uint64,
	) (
		result runtime.Result[uint64, runtime.Error],
		err error,
	)
	Delete(
		ctx context.Context,
		key string,
		ifRevision *uint64,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type storage struct {
	owner domain.ExtensionID
	ports Ports
}

func New(
	owner domain.ExtensionID,
	ports Ports,
) Storage {
	return &storage{owner: owner, ports: ports}
}

func checkStorageKey(
	key string,
) error {
	if key == "" {
		return fault.Invalid{Reason: emptyStorageKey}
	}
	return nil
}

func (s *storage) admit(
	ctx context.Context,
	growth int,
) error {
	if growth <= 0 {
		return nil
	}
	used, err := s.ports.Usage.Used(ctx, s.owner)
	if err != nil {
		return fmt.Errorf(storageFullShape, "usage", err)
	}
	if used+uint64(growth) > uint64(ceiling.MaxStorageBytes) {
		return fmt.Errorf(storageFullShape, s.owner, ceiling.ErrFull)
	}
	return nil
}

func (s *storage) Get(
	ctx context.Context,
	key string,
) (
	result runtime.Result[*runtime.StorageEntry, runtime.Error],
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return outcome.Failed[*runtime.StorageEntry](err), nil
	}
	entry, found, err := s.ports.Entries.Get(ctx, s.owner, key)
	if err != nil {
		return outcome.Failed[*runtime.StorageEntry](err), nil
	}
	if !found {
		return outcome.Succeeded[*runtime.StorageEntry](nil), nil
	}
	return outcome.Succeeded(&runtime.StorageEntry{Value: entry.Value, Revision: entry.Revision}), nil
}

func (s *storage) List(
	ctx context.Context,
	prefix string,
) (
	result runtime.Result[[]string, runtime.Error],
	err error,
) {
	keys, listErr := s.ports.Entries.List(ctx, s.owner, prefix)
	return outcome.Settled2(keys, listErr), nil
}

const unknownStorageOp = "storage op has an unknown shape"

func (s *storage) Batch(
	ctx context.Context,
	ops []runtime.StorageOp,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(s.batch(ctx, ops)), nil
}

func (s *storage) batch(
	ctx context.Context,
	ops []runtime.StorageOp,
) (
	err error,
) {
	converted, err := convertStorageOps(ops)
	if err != nil {
		return err
	}
	growth, err := s.batchGrowth(ctx, converted)
	if err != nil {
		return err
	}
	if err = s.admit(ctx, growth); err != nil {
		return err
	}
	return s.ports.Batches.Batch(ctx, s.owner, converted)
}

func (s *storage) batchGrowth(
	ctx context.Context,
	ops []storageop.StorageOp,
) (
	growth int,
	err error,
) {
	sizes := map[string]int{}
	for _, op := range ops {
		delta, deltaErr := s.opGrowth(ctx, sizes, op)
		if deltaErr != nil {
			return 0, deltaErr
		}
		growth += delta
	}
	return growth, nil
}

func (s *storage) opGrowth(
	ctx context.Context,
	sizes map[string]int,
	op storageop.StorageOp,
) (
	delta int,
	err error,
) {
	size, known := sizes[op.Key]
	if !known {
		prior, rememberErr := s.remember(ctx, op.Key)
		if rememberErr != nil {
			return 0, rememberErr
		}
		size = len(prior)
	}
	next := 0
	if op.Kind == storageop.StorageSet {
		next = len(op.Value)
	}
	sizes[op.Key] = next
	return next - size, nil
}

func convertStorageOps(
	ops []runtime.StorageOp,
) (
	converted []storageop.StorageOp,
	err error,
) {
	converted = make([]storageop.StorageOp, 0, len(ops))
	for _, op := range ops {
		next, convertErr := convertStorageOp(op)
		if convertErr != nil {
			return nil, convertErr
		}
		converted = append(converted, next)
	}
	return converted, nil
}

func convertStorageOp(
	op runtime.StorageOp,
) (
	converted storageop.StorageOp,
	err error,
) {
	switch value := op.(type) {
	case runtime.StorageOpSet:
		converted = storageop.StorageOp{Kind: storageop.StorageSet, Key: value.Value.F0, Value: value.Value.F1, IfRevision: value.Value.F2}
	case runtime.StorageOpDelete:
		converted = storageop.StorageOp{Kind: storageop.StorageDelete, Key: value.Value.F0, IfRevision: value.Value.F1}
	default:
		return converted, fault.Invalid{Reason: unknownStorageOp}
	}
	return converted, checkStorageKey(converted.Key)
}

func (s *storage) BlobPut(
	ctx context.Context,
	key string,
	data []uint8,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(s.putBlob(ctx, key, data)), nil
}

func (s *storage) putBlob(
	ctx context.Context,
	key string,
	data []uint8,
) (
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return err
	}
	prior, err := s.rememberBlob(ctx, key)
	if err != nil {
		return err
	}
	if err = s.admit(ctx, len(data)-len(prior)); err != nil {
		return err
	}
	return s.ports.Puts.PutBlob(ctx, s.owner, key, data)
}

func (s *storage) BlobGet(
	ctx context.Context,
	key string,
) (
	result runtime.Result[*[]uint8, runtime.Error],
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return outcome.Failed[*[]uint8](err), nil
	}
	data, found, err := s.ports.Blobs.GetBlob(ctx, s.owner, key)
	if err != nil {
		return outcome.Failed[*[]uint8](err), nil
	}
	if !found {
		return outcome.Succeeded[*[]uint8](nil), nil
	}
	return outcome.Succeeded(&data), nil
}

func (s *storage) BlobDelete(
	ctx context.Context,
	key string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(s.dropBlob(ctx, key)), nil
}

func (s *storage) dropBlob(
	ctx context.Context,
	key string,
) (
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return err
	}
	if _, err = s.rememberBlob(ctx, key); err != nil {
		return err
	}
	return s.ports.Puts.DeleteBlob(ctx, s.owner, key)
}

func (s *storage) BlobList(
	ctx context.Context,
	prefix string,
) (
	result runtime.Result[[]string, runtime.Error],
	err error,
) {
	keys, listErr := s.ports.Blobs.ListBlobs(ctx, s.owner, prefix)
	return outcome.Settled2(keys, listErr), nil
}

const (
	entrySlot = "entry:"
	blobSlot  = "blob:"
)

func (s *storage) remember(
	ctx context.Context,
	key string,
) (
	prior []byte,
	err error,
) {
	entry, found, err := s.ports.Entries.Get(ctx, s.owner, key)
	if err != nil {
		return nil, fmt.Errorf("storage: read %s: %w", key, err)
	}
	journal, inside := undolog.For(ctx, s.owner)
	if !inside || journal.Has(entrySlot+key) {
		return entry.Value, nil
	}
	journal.Note(entrySlot+key, func(undo context.Context) error {
		if !found {
			return s.ports.Writes.Delete(undo, s.owner, key, nil)
		}
		_, restoreErr := s.ports.Writes.Set(undo, s.owner, key, entry.Value, nil)
		return restoreErr
	})
	return entry.Value, nil
}

func (s *storage) rememberBlob(
	ctx context.Context,
	key string,
) (
	prior []byte,
	err error,
) {
	data, found, err := s.ports.Blobs.GetBlob(ctx, s.owner, key)
	if err != nil {
		return nil, fmt.Errorf("storage: read blob %s: %w", key, err)
	}
	journal, inside := undolog.For(ctx, s.owner)
	if !inside || journal.Has(blobSlot+key) {
		return data, nil
	}
	journal.Note(blobSlot+key, func(undo context.Context) error {
		if !found {
			return s.ports.Puts.DeleteBlob(undo, s.owner, key)
		}
		return s.ports.Puts.PutBlob(undo, s.owner, key, data)
	})
	return data, nil
}

func (s *storage) Set(
	ctx context.Context,
	key string,
	value []uint8,
	ifRevision *uint64,
) (
	result runtime.Result[uint64, runtime.Error],
	err error,
) {
	revision, writeErr := s.set(ctx, key, value, ifRevision)
	return outcome.Settled2(revision, writeErr), nil
}

func (s *storage) set(
	ctx context.Context,
	key string,
	value []uint8,
	ifRevision *uint64,
) (
	revision uint64,
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return 0, err
	}
	prior, err := s.remember(ctx, key)
	if err != nil {
		return 0, err
	}
	if err = s.admit(ctx, len(value)-len(prior)); err != nil {
		return 0, err
	}
	return s.ports.Writes.Set(ctx, s.owner, key, value, ifRevision)
}

func (s *storage) Delete(
	ctx context.Context,
	key string,
	ifRevision *uint64,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(s.remove(ctx, key, ifRevision)), nil
}

func (s *storage) remove(
	ctx context.Context,
	key string,
	ifRevision *uint64,
) (
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return err
	}
	if _, err = s.remember(ctx, key); err != nil {
		return err
	}
	return s.ports.Writes.Delete(ctx, s.owner, key, ifRevision)
}
