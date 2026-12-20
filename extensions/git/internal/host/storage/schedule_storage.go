package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type ScheduleStorage interface {
	List(prefix string) (keys []string, err error)
	Delete(key string) error
}

func NewScheduleStorage(imports kv.Imports) ScheduleStorage {
	return store.Schedule{Store: kv.Client{Imports: imports}}
}
