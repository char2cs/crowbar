package storage

import "go.bytecodealliance.org/cm"

type MigrateStore struct {
	store client
}

func NewMigrateStore(imports Imports) MigrateStore {
	return MigrateStore{store: client{imports: imports}}
}

func (s MigrateStore) Set(
	key string,
	value []byte,
) error {
	return s.store.set(key, value, cm.None[uint64]())
}
