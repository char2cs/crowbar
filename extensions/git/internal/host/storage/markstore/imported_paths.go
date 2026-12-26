package markstore

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

const markedRoot = "badged/"

type importedPaths struct {
	store kv.Client
}

func New(imports kv.Imports) Paths {
	return importedPaths{store: kv.New(imports)}
}

func (m importedPaths) Badged(folder string) (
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

func (m importedPaths) Record(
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
