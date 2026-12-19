package storage

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type ScheduleStorage interface {
	List(prefix string) (keys []string, err error)
	Delete(key string) error
}

type scheduleStorage struct {
	store kv.Client
}

func NewScheduleStorage(imports Imports) ScheduleStorage {
	return scheduleStorage{store: kv.Client{Imports: imports}}
}

func (s scheduleStorage) List(prefix string) (
	keys []string,
	err error,
) {
	return s.store.List(prefix)
}

func (s scheduleStorage) Delete(key string) error {
	return s.store.Delete(key, cm.None[uint64]())
}
