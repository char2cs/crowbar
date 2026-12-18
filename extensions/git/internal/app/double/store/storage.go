package store

import (
	"errors"

	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"go.bytecodealliance.org/cm"
)

type (
	tstorageGetResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	tstorageSetResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	tstorageDeleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	tstorageListResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

func tstorageEncodeFault(err error) types.Error {
	var fault fakefault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(fault.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(fault.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(fault.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(fault.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(fault.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	case fakefault.KindFailed:
		return types.ErrorFailed(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func StorageTable(store *fakestorage.Storage) storage.Imports {
	return storage.Imports{
		Get: func(key string) tstorageGetResult {
			entry, found, err := store.Get(key)
			if err != nil {
				return cm.Err[tstorageGetResult](tstorageEncodeFault(err))
			}
			if !found {
				return cm.OK[tstorageGetResult](cm.None[witstorage.Entry]())
			}
			return cm.OK[tstorageGetResult](
				cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}),
			)
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) tstorageSetResult {
			revision, err := store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[tstorageSetResult](tstorageEncodeFault(err))
			}
			return cm.OK[tstorageSetResult](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) tstorageDeleteResult {
			if err := store.Delete(key, ifRevision.Some()); err != nil {
				return cm.Err[tstorageDeleteResult](tstorageEncodeFault(err))
			}
			return cm.OK[tstorageDeleteResult](struct{}{})
		},
		List: func(prefix string) tstorageListResult {
			keys, err := store.List(prefix)
			if err != nil {
				return cm.Err[tstorageListResult](tstorageEncodeFault(err))
			}
			return cm.OK[tstorageListResult](cm.ToList(keys))
		},
	}
}
