package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type MigrateStore interface {
	Set(key string, value []byte) error
}

type migrateStore struct {
	store kv.Client
}

func NewMigrateStore(imports Imports) MigrateStore {
	return migrateStore{store: kv.Client{Imports: imports}}
}

func (s migrateStore) Set(
	key string,
	value []byte,
) error {
	return s.store.Set(key, value, cm.None[uint64]())
}
