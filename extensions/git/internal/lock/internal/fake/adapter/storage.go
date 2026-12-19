package adapter

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

type storage struct {
	storage *domainstorage.Storage
}

func NewStorage(host *domainstorage.Storage) record.Store {
	return storage{storage: host}
}

func (a storage) Get(key string) (
	entry scope.Entry,
	found bool,
	err error,
) {
	stored, found, err := a.storage.Get(key)
	return scope.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (a storage) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	_, err := a.storage.Set(key, value, &ifRevision)
	var failure fault.Error
	if !errors.As(err, &failure) || failure.Kind != fault.KindConflict {
		return err
	}
	return veto.ConflictError{Revision: failure.Revision}
}
