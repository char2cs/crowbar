package storage

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	"go.bytecodealliance.org/cm"
)

const markedRoot = "badged/"

type Marked struct {
	store client
}

func NewMarked(imports Imports) Marked {
	return Marked{store: client{imports: imports}}
}

func (m Marked) Badged(folder string) (
	paths []string,
	err error,
) {
	current, found, err := m.store.get(markedRoot + folder)
	if err != nil || !found {
		return nil, err
	}
	if err = guest.DecodeJSON(current.value, &paths); err != nil {
		return nil, fmt.Errorf("storage: decode badged %s: %w", folder, err)
	}
	return paths, nil
}

func (m Marked) Record(
	folder string,
	paths []string,
) error {
	if len(paths) == 0 {
		return m.store.delete(markedRoot+folder, cm.None[uint64]())
	}
	encoded, err := guest.EncodeJSON(paths)
	if err != nil {
		return fmt.Errorf("storage: encode badged %s: %w", folder, err)
	}
	return m.store.set(markedRoot+folder, encoded, cm.None[uint64]())
}
