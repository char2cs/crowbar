package storage_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/internal/fixture/kvfix"
)

func writeAll(
	t *testing.T,
	migrated storage.MigrateStore,
	values []string,
) {
	t.Helper()
	for _, value := range values {
		kvfix.RequireNoError(t, migrated.Set("locks/a", []byte(value)))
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
			store := fake.NewStorage(fake.NewFaults())
			migrated := storage.NewMigrateStore(kvfix.TableOf(store))
			writeAll(t, migrated, tc.writes)
			entry, found, err := store.Get("locks/a")
			kvfix.RequireNoError(t, err)
			kvfix.RequireEqual(t, found, true)
			kvfix.RequireEqual(t, string(entry.Value), tc.wantValue)
			kvfix.RequireEqual(t, entry.Revision, tc.wantRev)
		})
	}
}

func TestMigrateStorePropagatesFaults(t *testing.T) {
	cases := []struct {
		name string
		kind fake.ErrorKind
		want problem.ErrorKind
	}{
		{"full", fake.KindFull, problem.KindFull},
		{"unavailable", fake.KindUnavailable, problem.KindUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			faults := fake.NewFaults()
			faults.Inject(fake.CallStorageSet, fake.NewError(tc.kind, "fault"), 1)
			migrated := storage.NewMigrateStore(kvfix.TableOf(fake.NewStorage(faults)))
			kvfix.RequireKind(t, migrated.Set("locks/a", nil), tc.want)
		})
	}
}
