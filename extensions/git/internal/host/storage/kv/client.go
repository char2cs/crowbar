package kv

import (
	"errors"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

type Client struct {
	Imports Imports
}

func (c Client) Get(key string) (
	current record,
	found bool,
	err error,
) {
	result := c.Imports.Get(key)
	if problem := result.Err(); problem != nil {
		return record{}, false, host.Error(*problem)
	}
	entry := result.OK().Some()
	if entry == nil {
		return record{}, false, nil
	}
	return record{Value: entry.Value.Slice(), Revision: entry.Revision}, true, nil
}

func (c Client) Set(
	key string,
	value []byte,
	ifRevision cm.Option[uint64],
) error {
	result := c.Imports.Set(key, cm.ToList(value), ifRevision)
	if problem := result.Err(); problem != nil {
		return host.Error(*problem)
	}
	return nil
}

func (c Client) Delete(
	key string,
	ifRevision cm.Option[uint64],
) error {
	result := c.Imports.Delete(key, ifRevision)
	if problem := result.Err(); problem != nil {
		return host.Error(*problem)
	}
	return nil
}

func (c Client) List(prefix string) (
	keys []string,
	err error,
) {
	result := c.Imports.List(prefix)
	if problem := result.Err(); problem != nil {
		return nil, host.Error(*problem)
	}
	return result.OK().Slice(), nil
}

func ConflictRevision(err error) (
	revision uint64,
	conflicted bool,
) {
	var failure problem.Error
	if errors.As(err, &failure) && failure.Kind == problem.KindConflict {
		return failure.Revision, true
	}
	return 0, false
}
