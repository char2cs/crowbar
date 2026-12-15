package storage_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"go.bytecodealliance.org/cm"
)

type (
	getResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	setResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	deleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	listResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

func encodeFault(err error) types.Error {
	var fault fake.Error
	if !errors.As(err, &fault) {
		return types.ErrorFailed(err.Error())
	}
	switch fault.Kind {
	case fake.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(fault.Message))
	case fake.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(fault.Message))
	case fake.KindUnavailable:
		return types.ErrorUnavailable(fault.Message)
	case fake.KindInvalid:
		return types.ErrorInvalid(fault.Message)
	case fake.KindNotFound:
		return types.ErrorNotFound(fault.Message)
	case fake.KindConflict:
		return types.ErrorConflict(fault.Revision)
	case fake.KindTimeout:
		return types.ErrorTimeout()
	case fake.KindCancelled:
		return types.ErrorCancelled()
	case fake.KindFull:
		return types.ErrorFull()
	case fake.KindFailed:
		return types.ErrorFailed(fault.Message)
	}
	return types.ErrorFailed(fault.Message)
}

func tableOf(store *fake.Storage) storage.Imports {
	return storage.Imports{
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

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
}

func requireKind(
	t *testing.T,
	err error,
	want guest.ErrorKind,
) {
	t.Helper()
	var failure guest.Error
	if !errors.As(err, &failure) {
		t.Fatalf("got %v, want a guest error of kind %q", err, want)
	}
	requireEqual(t, failure.Kind, want)
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func seeded(
	t *testing.T,
	keys ...string,
) *fake.Storage {
	t.Helper()
	store := fake.NewStorage(fake.NewFaults())
	for _, key := range keys {
		_, err := store.Set(key, []byte(key), nil)
		requireNoError(t, err)
	}
	return store
}

func TestClientListsKeysByPrefixThroughTheImportTable(t *testing.T) {
	reader := storage.NewReviewReader(tableOf(seeded(t, "review/a/2", "review/a/1", "review/b/1")))
	cases := []struct {
		name   string
		prefix string
		want   []string
	}{
		{"one owner", "review/a/", []string{"review/a/1", "review/a/2"}},
		{"everything", "review/", []string{"review/a/1", "review/a/2", "review/b/1"}},
		{"nothing", "locks/", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			keys, err := reader.List(tc.prefix)
			requireNoError(t, err)
			requireEqual(t, slices.Equal(keys, tc.want), true)
		})
	}
}
