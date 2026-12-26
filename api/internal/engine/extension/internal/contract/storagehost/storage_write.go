package storagehost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (s *storage) Set(
	ctx context.Context,
	key string,
	value []uint8,
	ifRevision *uint64,
) (
	result witabi.Result[uint64, wittypes.Error],
	err error,
) {
	revision, writeErr := s.set(ctx, key, value, ifRevision)
	return witresult.Settled2(revision, writeErr), nil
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
	stored, err := s.size(ctx, key)
	if err != nil {
		return 0, err
	}
	if err = s.Admit(ctx, len(value)-stored); err != nil {
		return 0, err
	}
	return s.current(ctx).Writes.Set(ctx, s.owner, key, value, ifRevision)
}

func (s *storage) Delete(
	ctx context.Context,
	key string,
	ifRevision *uint64,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(s.remove(ctx, key, ifRevision)), nil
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
	return s.current(ctx).Writes.Delete(ctx, s.owner, key, ifRevision)
}

func (s *storage) size(
	ctx context.Context,
	key string,
) (
	bytes int,
	err error,
) {
	entry, _, err := s.current(ctx).Entries.Get(ctx, s.owner, key)
	if err != nil {
		return 0, fmt.Errorf("storage: read %s: %w", key, err)
	}
	return len(entry.Value), nil
}
