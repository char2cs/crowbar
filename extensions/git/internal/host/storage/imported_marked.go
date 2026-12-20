package storage

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/kv"
)

type importedMarked struct {
	store kv.Client
}

func (m importedMarked) Badged(folder string) (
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

func (m importedMarked) Record(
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
