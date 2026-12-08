package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	emptyStorageKey  = "storage key is empty"
	storageFullShape = "storage: %s: %w"
)

type Storage struct {
	owner domain.ExtensionID
	ports StoragePorts
}

func NewStorage(
	owner domain.ExtensionID,
	ports StoragePorts,
) *Storage {
	return &Storage{owner: owner, ports: ports}
}

func checkStorageKey(
	key string,
) error {
	if key == "" {
		return model.Invalid{Reason: emptyStorageKey}
	}
	return nil
}

func (s *Storage) admit(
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
	if used+uint64(growth) > uint64(model.MaxStorageBytes) {
		return fmt.Errorf(storageFullShape, s.owner, model.ErrFull)
	}
	return nil
}

func (s *Storage) Get(
	ctx context.Context,
	key string,
) (
	result runtime.Result[*runtime.StorageEntry, runtime.Error],
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return failed[*runtime.StorageEntry](err), nil
	}
	entry, found, err := s.ports.Entries.Get(ctx, s.owner, key)
	if err != nil {
		return failed[*runtime.StorageEntry](err), nil
	}
	if !found {
		return succeeded[*runtime.StorageEntry](nil), nil
	}
	return succeeded(&runtime.StorageEntry{Value: entry.Value, Revision: entry.Revision}), nil
}

func (s *Storage) List(
	ctx context.Context,
	prefix string,
) (
	result runtime.Result[[]string, runtime.Error],
	err error,
) {
	keys, listErr := s.ports.Entries.List(ctx, s.owner, prefix)
	return settled2(keys, listErr), nil
}
