package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type LockStore interface {
	Get(key string) (entry lock.Entry, found bool, err error)
	Set(key string, value []byte, ifRevision uint64) error
}

func NewLockStore(imports Imports) LockStore {
	return importedLockStore{store: kv.Client{Imports: imports}}
}
