package storage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

const markedRoot = "badged/"

type Marked interface {
	Badged(folder string) (paths []string, err error)
	Record(folder string, paths []string) error
}

func NewMarked(imports Imports) Marked {
	return importedMarked{store: kv.Client{Imports: imports}}
}
