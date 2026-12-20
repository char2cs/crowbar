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

func TableOf(store *domainstorage.Storage) storage.Imports {
	return storage.Imports{
		Get: func(key string) cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error] {
			entry, found, err := store.Get(key)
			if err != nil {
				return cm.Err[cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]](fault.Wire(err))
			}
			if !found {
				return cm.OK[cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]](cm.None[witstorage.Entry]())
			}
			return cm.OK[cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]](
				cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}),
			)
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) cm.Result[witstorage.ErrorShape, uint64, witstorage.Error] {
			revision, err := store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]](fault.Wire(err))
			}
			return cm.OK[cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) cm.Result[witstorage.Error, struct{}, witstorage.Error] {
			if err := store.Delete(key, ifRevision.Some()); err != nil {
				return cm.Err[cm.Result[witstorage.Error, struct{}, witstorage.Error]](fault.Wire(err))
			}
			return cm.OK[cm.Result[witstorage.Error, struct{}, witstorage.Error]](struct{}{})
		},
		List: func(prefix string) cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error] {
			keys, err := store.List(prefix)
			if err != nil {
				return cm.Err[cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]](fault.Wire(err))
			}
			return cm.OK[cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]](cm.ToList(keys))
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
