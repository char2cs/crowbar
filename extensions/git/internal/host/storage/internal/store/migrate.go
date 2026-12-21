package store

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type Migrate struct {
	Store kv.Client
}

func (s Migrate) Set(
	key string,
	value []byte,
) error {
	return s.Store.Set(key, value, cm.None[uint64]())
}
