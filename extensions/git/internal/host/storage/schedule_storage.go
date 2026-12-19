package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type ScheduleStorage struct {
	store kv.Client
}

func NewScheduleStorage(imports Imports) ScheduleStorage {
	return ScheduleStorage{store: kv.Client{Imports: imports}}
}

func (s ScheduleStorage) List(prefix string) (
	keys []string,
	err error,
) {
	return s.store.List(prefix)
}

func (s ScheduleStorage) Delete(key string) error {
	return s.store.Delete(key, cm.None[uint64]())
}
