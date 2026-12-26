package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type importedScheduleStorage struct {
	store kv.Client
}

func NewScheduleStorage(imports kv.Imports) ScheduleStorage {
	return importedScheduleStorage{store: kv.New(imports)}
}

func (s importedScheduleStorage) List(prefix string) (
	keys []string,
	err error,
) {
	return s.store.List(prefix)
}

func (s importedScheduleStorage) Delete(key string) error {
	return s.store.Delete(key, cm.None[uint64]())
}
