package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type LockStore struct {
	store client
}

func NewLockStore(imports Imports) LockStore {
	return LockStore{store: client{imports: imports}}
}

func (s LockStore) Get(key string) (
	entry lock.Entry,
	found bool,
	err error,
) {
	current, found, err := s.store.get(key)
	if err != nil || !found {
		return lock.Entry{}, false, err
	}
	return lock.Entry{Value: current.value, Revision: current.revision}, true, nil
}

func (s LockStore) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	err := s.store.set(key, value, cm.Some(ifRevision))
	if revision, conflicted := conflictRevision(err); conflicted {
		return lock.ConflictError{Revision: revision}
	}
	return err
}
