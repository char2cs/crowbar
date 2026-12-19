package storagefake

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/host/fault"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

type (
	getResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	setResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	deleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	listResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

func TableOf(store *domainstorage.Storage) storage.Imports {
	return storage.Imports{
		Get: func(key string) getResult {
			entry, found, err := store.Get(key)
			if err != nil {
				return cm.Err[getResult](fault.Wire(err))
			}
			if !found {
				return cm.OK[getResult](cm.None[witstorage.Entry]())
			}
			return cm.OK[getResult](
				cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}),
			)
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) setResult {
			revision, err := store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[setResult](fault.Wire(err))
			}
			return cm.OK[setResult](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) deleteResult {
			if err := store.Delete(key, ifRevision.Some()); err != nil {
				return cm.Err[deleteResult](fault.Wire(err))
			}
			return cm.OK[deleteResult](struct{}{})
		},
		List: func(prefix string) listResult {
			keys, err := store.List(prefix)
			if err != nil {
				return cm.Err[listResult](fault.Wire(err))
			}
			return cm.OK[listResult](cm.ToList(keys))
		},
	}
}

func Seeded(keys ...string) (
	store *domainstorage.Storage,
	err error,
) {
	store = domainstorage.NewStorage(domainfault.NewFaults())
	for _, key := range keys {
		if _, err = store.Set(key, []byte(key), nil); err != nil {
			return nil, fmt.Errorf("storagefake: seed %s: %w", key, err)
		}
	}
	return store, nil
}
