package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type MigrateStore interface {
	Set(key string, value []byte) error
}

func NewMigrateStore(imports kv.Imports) MigrateStore {
	return store.Migrate{Store: kv.Client{Imports: imports}}
}
