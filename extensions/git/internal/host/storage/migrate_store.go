package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type MigrateStore interface {
	Set(key string, value []byte) error
}

func NewMigrateStore(imports Imports) MigrateStore {
	return importedMigrateStore{store: kv.Client{Imports: imports}}
}
