package storage

import (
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
	if failure := result.Err(); failure != nil {
		return record{}, false, decodeError(*failure)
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
	if failure := result.Err(); failure != nil {
		return decodeError(*failure)
	}
	return nil
}

func (c client) delete(
	key string,
	ifRevision cm.Option[uint64],
) error {
	result := c.imports.Delete(key, ifRevision)
	if failure := result.Err(); failure != nil {
		return decodeError(*failure)
	}
	return nil
}

func (c client) list(prefix string) (
	keys []string,
	err error,
) {
	result := c.imports.List(prefix)
	if failure := result.Err(); failure != nil {
		return nil, decodeError(*failure)
	}
	return result.OK().Slice(), nil
}
