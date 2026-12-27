package rowstore

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

const pullRoot = "pulls/"

type records struct {
	store kv.Client
}

func NewRecords(imports kv.Imports) pr.Records {
	return records{store: kv.New(imports)}
}

func (r records) Load(folder string) (
	record pr.Record,
	found bool,
	err error,
) {
	current, found, err := r.store.Get(pullRoot + folder)
	if err != nil || !found {
		return pr.Record{}, false, err
	}
	if err = codec.DecodeJSON(current.Value, &record); err != nil {
		return pr.Record{}, false, fmt.Errorf("storage: decode pull request of %s: %w", folder, err)
	}
	return record, true, nil
}

func (r records) Save(
	folder string,
	record pr.Record,
) error {
	encoded, err := codec.EncodeJSON(record)
	if err != nil {
		return fmt.Errorf("storage: encode pull request of %s: %w", folder, err)
	}
	return r.store.Set(pullRoot+folder, encoded, cm.None[uint64]())
}
