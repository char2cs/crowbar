package kvfix

import (
	"errors"
	"reflect"
	"testing"

	"go.bytecodealliance.org/cm"

	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
)

type (
	getResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	setResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	deleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	listResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

func encodeFault(err error) types.Error {
	var fault domainfault.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case domainfault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	case domainfault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(fault.Message))
	case domainfault.KindUnavailable:
		return types.ErrorUnavailable(fault.Message)
	case domainfault.KindInvalid:
		return types.ErrorInvalid(fault.Message)
	case domainfault.KindNotFound:
		return types.ErrorNotFound(fault.Message)
	case domainfault.KindConflict:
		return types.ErrorConflict(fault.Revision)
	case domainfault.KindTimeout:
		return types.ErrorTimeout()
	case domainfault.KindCancelled:
		return types.ErrorCancelled()
	case domainfault.KindFull:
		return types.ErrorFull()
	case domainfault.KindFailed:
		return types.ErrorFailed(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func TableOf(store *storage.Storage) kv.Imports {
	return kv.Imports{
		Get: func(key string) getResult {
			entry, found, err := store.Get(key)
			if err != nil {
				return cm.Err[getResult](encodeFault(err))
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
				return cm.Err[setResult](encodeFault(err))
			}
			return cm.OK[setResult](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) deleteResult {
			if err := store.Delete(key, ifRevision.Some()); err != nil {
				return cm.Err[deleteResult](encodeFault(err))
			}
			return cm.OK[deleteResult](struct{}{})
		},
		List: func(prefix string) listResult {
			keys, err := store.List(prefix)
			if err != nil {
				return cm.Err[listResult](encodeFault(err))
			}
			return cm.OK[listResult](cm.ToList(keys))
		},
	}
}

func RequireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func RequireError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
}

func RequireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	var failure problem.Error
	if !errors.As(err, &failure) {
		t.Fatalf("got %v, want a guest error of kind %q", err, want)
	}
	RequireEqual(t, failure.Kind, want)
}

func RequireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func Seeded(
	t *testing.T,
	keys ...string,
) *storage.Storage {
	t.Helper()
	store := storage.NewStorage(domainfault.NewFaults())
	for _, key := range keys {
		_, err := store.Set(key, []byte(key), nil)
		RequireNoError(t, err)
	}
	return store
}
