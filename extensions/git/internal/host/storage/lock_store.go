package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type LockStore struct {
	store kv.Client
}

func NewLockStore(imports kv.Imports) LockStore {
	return LockStore{store: kv.Client{Imports: imports}}
}

func (s LockStore) Get(key string) (
	entry lock.Entry,
	found bool,
	err error,
) {
	current, found, err := s.store.Get(key)
	if err != nil || !found {
		return lock.Entry{}, false, err
	}
	return lock.Entry{Value: current.Value, Revision: current.Revision}, true, nil
}

func (s LockStore) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	err := s.store.Set(key, value, cm.Some(ifRevision))
	if revision, conflicted := kv.ConflictRevision(err); conflicted {
		return lock.ConflictError{Revision: revision}
	}
	return err
}
