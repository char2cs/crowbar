package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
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
	result witabi.Result[*witstorage.Entry, wittypes.Error],
	err error,
) {
	if err = checkStorageKey(key); err != nil {
		return failed[*witstorage.Entry](err), nil
	}
	entry, found, err := s.ports.Entries.Get(ctx, s.owner, key)
	if err != nil {
		return failed[*witstorage.Entry](err), nil
	}
	if !found {
		return succeeded[*witstorage.Entry](nil), nil
	}
	return succeeded(&witstorage.Entry{Value: entry.Value, Revision: entry.Revision}), nil
}

func (s *Storage) List(
	ctx context.Context,
	prefix string,
) (
	result witabi.Result[[]string, wittypes.Error],
	err error,
) {
	keys, listErr := s.ports.Entries.List(ctx, s.owner, prefix)
	return settled2(keys, listErr), nil
}
