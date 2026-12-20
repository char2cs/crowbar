package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type importedLockStore struct {
	store kv.Client
}

func (s importedLockStore) Get(key string) (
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

func (s importedLockStore) Set(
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
