package store

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type Schedule struct {
	Store kv.Client
}

func (s Schedule) List(prefix string) (
	keys []string,
	err error,
) {
	return s.Store.List(prefix)
}

func (s Schedule) Delete(key string) error {
	return s.Store.Delete(key, cm.None[uint64]())
}
