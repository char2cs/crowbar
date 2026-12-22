package kv

import (
	"errors"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

type importedClient struct {
	imports Imports
}

func New(imports Imports) Client {
	return importedClient{imports: imports}
}

func (c importedClient) Get(key string) (
	current record,
	found bool,
	err error,
) {
	result := c.imports.Get(key)
	if failure := result.Err(); failure != nil {
		return record{}, false, host.Error(*failure)
	}
	entry := result.OK().Some()
	if entry == nil {
		return record{}, false, nil
	}
	return record{Value: entry.Value.Slice(), Revision: entry.Revision}, true, nil
}

func (c importedClient) Set(
	key string,
	value []byte,
	ifRevision cm.Option[uint64],
) error {
	result := c.imports.Set(key, cm.ToList(value), ifRevision)
	if failure := result.Err(); failure != nil {
		return host.Error(*failure)
	}
	return nil
}

func (c importedClient) Delete(
	key string,
	ifRevision cm.Option[uint64],
) error {
	result := c.imports.Delete(key, ifRevision)
	if failure := result.Err(); failure != nil {
		return host.Error(*failure)
	}
	return nil
}

func (c importedClient) List(prefix string) (
	keys []string,
	err error,
) {
	result := c.imports.List(prefix)
	if failure := result.Err(); failure != nil {
		return nil, host.Error(*failure)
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
