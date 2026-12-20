package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type importedMigrateStore struct {
	store kv.Client
}

func (s importedMigrateStore) Set(
	key string,
	value []byte,
) error {
	return s.store.Set(key, value, cm.None[uint64]())
}
