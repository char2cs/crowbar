package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type Marked interface {
	Badged(folder string) (paths []string, err error)
	Record(folder string, paths []string) error
}

func NewMarked(imports kv.Imports) Marked {
	return store.Marked{Store: kv.Client{Imports: imports}}
}
