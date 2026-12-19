package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type LockStore interface {
	Get(key string) (entry scope.Entry, found bool, err error)
	Set(key string, value []byte, ifRevision uint64) error
}

type lockStore struct {
	store kv.Client
}

func NewLockStore(imports Imports) LockStore {
	return lockStore{store: kv.Client{Imports: imports}}
}

func (s lockStore) Get(key string) (
	entry scope.Entry,
	found bool,
	err error,
) {
	current, found, err := s.store.Get(key)
	if err != nil || !found {
		return scope.Entry{}, false, err
	}
	return scope.Entry{Value: current.Value, Revision: current.Revision}, true, nil
}

func (s lockStore) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	err := s.store.Set(key, value, cm.Some(ifRevision))
	if revision, conflicted := kv.ConflictRevision(err); conflicted {
		return veto.ConflictError{Revision: revision}
	}
	return err
}
