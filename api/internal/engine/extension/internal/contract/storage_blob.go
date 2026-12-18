package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func (s *Storage) BlobPut(
	ctx context.Context,
	key string,
	data []uint8,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return settledUnit(s.putBlob(ctx, key, data)), nil
}

func (s *Storage) putBlob(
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

func (s *Storage) BlobGet(
	ctx context.Context,
	key string,
) (
	result wit.Result[*[]uint8, wit.Error],
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return failed[*[]uint8](err), nil
	}
	data, found, err := s.ports.Blobs.GetBlob(ctx, s.owner, key)
	if err != nil {
		return failed[*[]uint8](err), nil
	}
	if !found {
		return succeeded[*[]uint8](nil), nil
	}
	return succeeded(&data), nil
}

func (s *Storage) BlobDelete(
	ctx context.Context,
	key string,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return settledUnit(s.dropBlob(ctx, key)), nil
}

func (s *Storage) dropBlob(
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

func (s *Storage) BlobList(
	ctx context.Context,
	prefix string,
) (
	result wit.Result[[]string, wit.Error],
	err error,
) {
	keys, listErr := s.ports.Blobs.ListBlobs(ctx, s.owner, prefix)
	return settled2(keys, listErr), nil
}
