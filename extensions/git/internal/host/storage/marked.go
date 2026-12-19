package storage

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

const markedRoot = "badged/"

type Marked interface {
	Badged(folder string) (paths []string, err error)
	Record(folder string, paths []string) error
}

type marked struct {
	store kv.Client
}

func NewMarked(imports Imports) Marked {
	return marked{store: kv.Client{Imports: imports}}
}

func (m marked) Badged(folder string) (
	paths []string,
	err error,
) {
	current, found, err := m.store.Get(markedRoot + folder)
	if err != nil || !found {
		return nil, err
	}
	if err = codec.DecodeJSON(current.Value, &paths); err != nil {
		return nil, fmt.Errorf("storage: decode badged %s: %w", folder, err)
	}
	return paths, nil
}

func (m marked) Record(
	folder string,
	paths []string,
) error {
	if len(paths) == 0 {
		return m.store.Delete(markedRoot+folder, cm.None[uint64]())
	}
	encoded, err := codec.EncodeJSON(paths)
	if err != nil {
		return fmt.Errorf("storage: encode badged %s: %w", folder, err)
	}
	return m.store.Set(markedRoot+folder, encoded, cm.None[uint64]())
}
