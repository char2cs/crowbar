package storage_test

import (
	"reflect"
	"testing"

	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	storagefake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/storage"
	domainstorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func TestNewLockStoreRoundTripsAnEntry(t *testing.T) {
	locks := storage.NewLockStore(storagefake.TableOf(domainstorage.NewStorage(domainfault.NewFaults())))
	requireNoError(t, locks.Set("locks/a", []byte("one"), 0))
	entry, found, err := locks.Get("locks/a")
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireEqual(t, string(entry.Value), "one")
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

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func seeded(
	t *testing.T,
	keys ...string,
) *domainstorage.Storage {
	t.Helper()
	backing, err := storagefake.Seeded(keys...)
	requireNoError(t, err)
	return backing
}
