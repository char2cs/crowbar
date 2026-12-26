package kv

import (
	"go.bytecodealliance.org/cm"
)

type Client interface {
	Get(key string) (
		current record,
		found bool,
		err error,
	)
	Set(
		key string,
		value []byte,
		ifRevision cm.Option[uint64],
	) error
	Delete(
		key string,
		ifRevision cm.Option[uint64],
	) error
	List(prefix string) (
		keys []string,
		err error,
	)
}
