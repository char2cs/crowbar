package store

import (
	"go.bytecodealliance.org/cm"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type Lock struct {
	Store kv.Client
}

func (s Lock) Get(key string) (
	entry scope.Entry,
	found bool,
	err error,
) {
	current, found, err := s.Store.Get(key)
	if err != nil || !found {
		return scope.Entry{}, false, err
	}
	return scope.Entry{Value: current.Value, Revision: current.Revision}, true, nil
}

func (s Lock) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	err := s.Store.Set(key, value, cm.Some(ifRevision))
	if revision, conflicted := kv.ConflictRevision(err); conflicted {
		return veto.ConflictError{Revision: revision}
	}
	return err
}
