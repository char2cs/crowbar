package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/internal/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
)

func writeAll(
	t *testing.T,
	migrated storage.MigrateStore,
	values []string,
) {
	t.Helper()
	for _, value := range values {
		requireNoError(t, migrated.Set("locks/a", []byte(value)))
	}
}

func TestMigrateStoreOverwritesWithoutARevision(t *testing.T) {
	cases := []struct {
		name      string
		writes    []string
		wantValue string
		wantRev   uint64
	}{
		{"first write", []string{"one"}, "one", 1},
		{"overwrite", []string{"one", "two"}, "two", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := fakestorage.NewStorage(fault.NewFaults())
			migrated := storage.NewMigrateStore(tableOf(store))
			writeAll(t, migrated, tc.writes)
			entry, found, err := store.Get("locks/a")
			requireNoError(t, err)
			requireEqual(t, found, true)
			requireEqual(t, string(entry.Value), tc.wantValue)
			requireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func TestMigrateStorePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		kind fault.ErrorKind
		want guest.ErrorKind
	}{
		{"full", fault.KindFull, guest.KindFull},
		{"unavailable", fault.KindUnavailable, guest.KindUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fault.NewFaults()
			faults.Inject(fault.CallStorageSet, fault.NewError(tc.kind, "fault"), 1)
			migrated := storage.NewMigrateStore(tableOf(fakestorage.NewStorage(faults)))
			requireKind(t, migrated.Set("locks/a", nil), tc.want)
		})
	}
}
