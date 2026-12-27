package rowstore

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/drift"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

const seenRoot = "seen/"

type marks struct {
	store kv.Client
}

func NewMarks(imports kv.Imports) drift.Seen {
	return marks{store: kv.New(imports)}
}

func (m marks) Load(repository string) (
	seen map[string]string,
	err error,
) {
	current, found, err := m.store.Get(seenRoot + repository)
	if err != nil || !found {
		return nil, err
	}
	if err = codec.DecodeJSON(current.Value, &seen); err != nil {
		return nil, fmt.Errorf("storage: decode what was seen of %s: %w", repository, err)
	}
	return seen, nil
}

func (m marks) Save(
	repository string,
	seen map[string]string,
) error {
	encoded, err := codec.EncodeJSON(seen)
	if err != nil {
		return fmt.Errorf("storage: encode what was seen of %s: %w", repository, err)
	}
	return m.store.Set(seenRoot+repository, encoded, cm.None[uint64]())
}
