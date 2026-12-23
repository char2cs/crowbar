package storagehost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (s *storage) BlobPut(
	ctx context.Context,
	key string,
	data []uint8,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(s.putBlob(ctx, key, data)), nil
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
	prior, _, err := s.current(ctx).Blobs.GetBlob(ctx, s.owner, key)
	if err != nil {
		return fmt.Errorf("storage: read blob %s: %w", key, err)
	}
	if err = s.Admit(ctx, len(data)-len(prior)); err != nil {
		return err
	}
	return s.current(ctx).Puts.PutBlob(ctx, s.owner, key, data)
}

func (s *storage) BlobGet(
	ctx context.Context,
	key string,
) (
	result witabi.Result[*[]uint8, wittypes.Error],
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return witresult.Failed[*[]uint8](err), nil
	}
	data, found, err := s.current(ctx).Blobs.GetBlob(ctx, s.owner, key)
	if err != nil {
		return witresult.Failed[*[]uint8](err), nil
	}
	if !found {
		return witresult.Succeeded[*[]uint8](nil), nil
	}
	return witresult.Succeeded(&data), nil
}

func (s *storage) BlobDelete(
	ctx context.Context,
	key string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(s.dropBlob(ctx, key)), nil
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
	return s.current(ctx).Puts.DeleteBlob(ctx, s.owner, key)
}

func (s *storage) BlobList(
	ctx context.Context,
	prefix string,
) (
	result witabi.Result[[]string, wittypes.Error],
	err error,
) {
	keys, listErr := s.current(ctx).Blobs.ListBlobs(ctx, s.owner, prefix)
	return witresult.Settled2(keys, listErr), nil
}
