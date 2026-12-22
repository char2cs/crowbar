package lockstore

import (
	"go.bytecodealliance.org/cm"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type importedEntries struct {
	store kv.Client
}

func New(imports kv.Imports) Entries {
	return importedEntries{store: kv.New(imports)}
}

func (s importedEntries) Get(key string) (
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

func (s importedEntries) Set(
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
