package storagehost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/storageport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	emptyStorageKey  = "storage key is empty"
	storageFullShape = "storage: %s: %w"
)

type Storage struct {
	owner extension.ID
	ports storageport.StoragePorts
}

func NewStorage(
	owner extension.ID,
	ports storageport.StoragePorts,
) *Storage {
	return &Storage{owner: owner, ports: ports}
}

func checkStorageKey(
	key string,
) error {
	if key == "" {
		return fault.Invalid{Reason: emptyStorageKey}
	}
	return nil
}

func (s *Storage) Admit(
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
	if used+uint64(growth) > uint64(quota.MaxStorageBytes) {
		return fmt.Errorf(storageFullShape, s.owner, ceiling.ErrFull)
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
		return outcome.Failed[*witstorage.Entry](err), nil
	}
	entry, found, err := s.ports.Entries.Get(ctx, s.owner, key)
	if err != nil {
		return outcome.Failed[*witstorage.Entry](err), nil
	}
	if !found {
		return outcome.Succeeded[*witstorage.Entry](nil), nil
	}
	return outcome.Succeeded(&witstorage.Entry{Value: entry.Value, Revision: entry.Revision}), nil
}

func (s *Storage) List(
	ctx context.Context,
	prefix string,
) (
	result witabi.Result[[]string, wittypes.Error],
	err error,
) {
	keys, listErr := s.ports.Entries.List(ctx, s.owner, prefix)
	return outcome.Settled2(keys, listErr), nil
}
