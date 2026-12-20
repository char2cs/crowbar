package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type LockStore interface {
	Get(key string) (entry scope.Entry, found bool, err error)
	Set(key string, value []byte, ifRevision uint64) error
}

func NewLockStore(imports kv.Imports) LockStore {
	return store.Lock{Store: kv.Client{Imports: imports}}
}
