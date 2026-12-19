package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type MigrateStore struct {
	store kv.Client
}

func NewMigrateStore(imports Imports) MigrateStore {
	return MigrateStore{store: kv.Client{Imports: imports}}
}

func (s MigrateStore) Set(
	key string,
	value []byte,
) error {
	return s.store.Set(key, value, cm.None[uint64]())
}
