package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type ScheduleStorage interface {
	List(prefix string) (keys []string, err error)
	Delete(key string) error
}

func NewScheduleStorage(imports Imports) ScheduleStorage {
	return importedScheduleStorage{store: kv.Client{Imports: imports}}
}
