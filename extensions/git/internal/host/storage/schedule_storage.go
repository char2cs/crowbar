package storage

import "go.bytecodealliance.org/cm"

type ScheduleStorage struct {
	store client
}

func NewScheduleStorage(imports Imports) ScheduleStorage {
	return ScheduleStorage{store: client{imports: imports}}
}

func (s ScheduleStorage) List(prefix string) (
	keys []string,
	err error,
) {
	return s.store.list(prefix)
}

func (s ScheduleStorage) Delete(key string) error {
	return s.store.delete(key, cm.None[uint64]())
}
