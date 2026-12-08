package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func (s *Storage) Set(
	ctx context.Context,
	key string,
	value []uint8,
	ifRevision *uint64,
) (
	result runtime.Result[uint64, runtime.Error],
	err error,
) {
	revision, writeErr := s.set(ctx, key, value, ifRevision)
	return settled2(revision, writeErr), nil
}

func (s *Storage) set(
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

func (s *Storage) Delete(
	ctx context.Context,
	key string,
	ifRevision *uint64,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return settledUnit(s.remove(ctx, key, ifRevision)), nil
}

func (s *Storage) remove(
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
