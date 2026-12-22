package lockhost

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type Records struct {
	storage *storage.Storage
}

func NewStorage(host *storage.Storage) *Records {
	return &Records{storage: host}
}

func (a Records) Get(key string) (
	entry scope.Entry,
	found bool,
	err error,
) {
	stored, found, err := a.storage.Get(key)
	return scope.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (a Records) Set(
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
