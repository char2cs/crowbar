package storage

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"go.bytecodealliance.org/cm"
)

type client struct {
	imports Imports
}

func (c client) get(key string) (
	current record,
	found bool,
	err error,
) {
	result := c.imports.Get(key)
	if problem := result.Err(); problem != nil {
		return record{}, false, wit.Error(*problem)
	}
	entry := result.OK().Some()
	if entry == nil {
		return record{}, false, nil
	}
	return record{value: entry.Value.Slice(), revision: entry.Revision}, true, nil
}

func (c client) set(
	key string,
	value []byte,
	ifRevision cm.Option[uint64],
) error {
	result := c.imports.Set(key, cm.ToList(value), ifRevision)
	if problem := result.Err(); problem != nil {
		return wit.Error(*problem)
	}
	return nil
}

func (c client) delete(
	key string,
	ifRevision cm.Option[uint64],
) error {
	result := c.imports.Delete(key, ifRevision)
	if problem := result.Err(); problem != nil {
		return wit.Error(*problem)
	}
	return nil
}

func (c client) list(prefix string) (
	keys []string,
	err error,
) {
	result := c.imports.List(prefix)
	if problem := result.Err(); problem != nil {
		return nil, wit.Error(*problem)
	}
	return result.OK().Slice(), nil
}

func conflictRevision(err error) (
	revision uint64,
	conflicted bool,
) {
	var failure guest.Error
	if errors.As(err, &failure) && failure.Kind == guest.KindConflict {
		return failure.Revision, true
	}
	return 0, false
}
